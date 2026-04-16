package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rafeco/glean-cmd/internal/debug"
)

const userAgent = "glean-cmd"

// TokenSource returns a fresh bearer token to use for the next request.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// staticToken is a TokenSource that always returns the same value.
type staticToken string

func (s staticToken) Token(context.Context) (string, error) { return string(s), nil }

// StaticToken adapts a literal token (e.g. from GLEAN_API_TOKEN) into a TokenSource.
func StaticToken(t string) TokenSource { return staticToken(t) }

// Client is a thin wrapper around Glean's Client REST API.
type Client struct {
	serverURL string
	tokens    TokenSource
	http      *http.Client
}

func New(serverURL string, ts TokenSource) *Client {
	return &Client{
		serverURL: serverURL,
		tokens:    ts,
		http:      &http.Client{Timeout: 60 * time.Second},
	}
}

// APIError carries a non-2xx response.
type APIError struct {
	Status int
	Path   string
	Body   string
}

func (e *APIError) Error() string {
	snippet := e.Body
	if len(snippet) > 300 {
		snippet = snippet[:300] + "..."
	}
	return fmt.Sprintf("glean %s: HTTP %d: %s", e.Path, e.Status, snippet)
}

func (c *Client) post(ctx context.Context, path string, body, out any) error {
	resp, err := c.postRaw(ctx, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) postRaw(ctx context.Context, path string, body any) (*http.Response, error) {
	buf, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	tok, err := c.tokens.Token(ctx)
	if err != nil {
		return nil, err
	}
	url := c.serverURL + "/rest/api/v1/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	debug.Logf("POST %s", url)
	debug.DumpHeaders("request", req.Header)
	debug.DumpBody("request", buf, 4096)

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	debug.Logf("HTTP %d in %s", resp.StatusCode, time.Since(start).Round(time.Millisecond))
	debug.DumpHeaders("response", resp.Header)
	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		debug.DumpBody("response", respBody, 4096)
		return nil, &APIError{Status: resp.StatusCode, Path: path, Body: string(respBody)}
	}
	// For non-streaming JSON responses we still want to dump the body when
	// --debug is on. Buffer it so the caller can re-read.
	if debug.Enabled() && !isStreamingResponse(resp) {
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		debug.DumpBody("response", respBody, 8192)
		resp.Body = io.NopCloser(bytes.NewReader(respBody))
	}
	return resp, nil
}

func isStreamingResponse(r *http.Response) bool {
	ct := r.Header.Get("Content-Type")
	return ct == "application/x-ndjson" ||
		ct == "application/jsonl" ||
		ct == "text/event-stream"
}
