package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rafeco/glean-cmd/internal/debug"
)

// DefaultScopes are requested on every login. offline_access yields a refresh
// token; the others cover the operations exposed by this CLI.
var DefaultScopes = []string{
	"offline_access",
	"search",
	"chat",
	"documents",
	"people",
	"entities",
}

// wellKnownURLs returns the candidate metadata URLs for an issuer URL, in
// order of preference: spec-correct (RFC 8414 §3.1), host-only, and the common
// suffix-style form some implementations use.
func wellKnownURLs(issuer string) ([]string, error) {
	u, err := url.Parse(issuer)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid authorization server URL: %q", issuer)
	}
	host := u.Scheme + "://" + u.Host
	pathPart := strings.TrimRight(u.Path, "/")
	specCorrect := host + "/.well-known/oauth-authorization-server" + pathPart
	hostOnly := host + "/.well-known/oauth-authorization-server"
	suffix := strings.TrimRight(issuer, "/") + "/.well-known/oauth-authorization-server"
	out := []string{specCorrect}
	if hostOnly != specCorrect {
		out = append(out, hostOnly)
	}
	if suffix != specCorrect && suffix != hostOnly {
		out = append(out, suffix)
	}
	return out, nil
}

// Metadata is the subset of RFC 8414 OAuth Authorization Server Metadata we use.
type Metadata struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	RegistrationEndpoint  string `json:"registration_endpoint"`
}

// Discover fetches OAuth metadata for serverURL via RFC 9728 (protected
// resource metadata) and RFC 8414 (auth server metadata).
func Discover(ctx context.Context, hc *http.Client, serverURL string) (*Metadata, error) {
	prURL := strings.TrimRight(serverURL, "/") + "/.well-known/oauth-protected-resource"
	var pr struct {
		AuthorizationServers []string `json:"authorization_servers"`
	}
	if err := getJSON(ctx, hc, prURL, &pr); err != nil {
		return nil, fmt.Errorf("discover protected resource: %w", err)
	}
	if len(pr.AuthorizationServers) == 0 {
		return nil, fmt.Errorf("no authorization servers advertised at %s", prURL)
	}
	// RFC 8414 §3.1: insert /.well-known/oauth-authorization-server BETWEEN
	// the host and any path component of the issuer. We try the spec-correct
	// form first, then fall back to host-only and the (incorrect but common)
	// suffix form.
	candidates, err := wellKnownURLs(pr.AuthorizationServers[0])
	if err != nil {
		return nil, err
	}
	var md Metadata
	var lastErr error
	for _, asURL := range candidates {
		debug.Logf("trying authorization server metadata: %s", asURL)
		if err := getJSON(ctx, hc, asURL, &md); err == nil {
			debug.Logf("authorization server metadata fetched from %s", asURL)
			lastErr = nil
			break
		} else {
			debug.Logf("metadata fetch failed: %v", err)
			lastErr = err
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("discover authorization server (tried %d URLs): %w", len(candidates), lastErr)
	}
	if md.AuthorizationEndpoint == "" || md.TokenEndpoint == "" {
		return nil, fmt.Errorf("authorization server %s missing required endpoints", pr.AuthorizationServers[0])
	}
	return &md, nil
}

// Register performs RFC 7591 dynamic client registration as a public client
// (no client secret, PKCE required).
func Register(ctx context.Context, hc *http.Client, md *Metadata, redirectURI string) (string, error) {
	if md.RegistrationEndpoint == "" {
		return "", fmt.Errorf("authorization server does not support dynamic client registration")
	}
	body := map[string]any{
		"client_name":                "glean-cmd",
		"redirect_uris":              []string{redirectURI},
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
		"scope":                      strings.Join(DefaultScopes, " "),
	}
	buf, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, md.RegistrationEndpoint, bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("client registration failed (HTTP %d): %s", resp.StatusCode, truncate(respBody, 400))
	}
	var out struct {
		ClientID string `json:"client_id"`
	}
	if err := json.Unmarshal(respBody, &out); err != nil {
		return "", fmt.Errorf("parse registration response: %w", err)
	}
	if out.ClientID == "" {
		return "", fmt.Errorf("registration response missing client_id")
	}
	return out.ClientID, nil
}

// PKCE holds a verifier/challenge pair.
type PKCE struct {
	Verifier  string
	Challenge string
}

func NewPKCE() (PKCE, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return PKCE{}, err
	}
	verifier := base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return PKCE{Verifier: verifier, Challenge: challenge}, nil
}

func RandomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// AuthorizeURL builds the authorization endpoint URL for the auth-code flow.
func AuthorizeURL(md *Metadata, clientID, redirectURI, state string, pkce PKCE, scopes []string) string {
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("state", state)
	q.Set("code_challenge", pkce.Challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("scope", strings.Join(scopes, " "))
	sep := "?"
	if strings.Contains(md.AuthorizationEndpoint, "?") {
		sep = "&"
	}
	return md.AuthorizationEndpoint + sep + q.Encode()
}

// TokenResponse is the standard RFC 6749 token endpoint response (subset).
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

func ExchangeCode(ctx context.Context, hc *http.Client, md *Metadata, clientID, code, redirectURI, verifier string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", clientID)
	form.Set("code_verifier", verifier)
	return postForm(ctx, hc, md.TokenEndpoint, form)
}

func RefreshTokens(ctx context.Context, hc *http.Client, md *Metadata, clientID, refreshToken string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("client_id", clientID)
	return postForm(ctx, hc, md.TokenEndpoint, form)
}

func postForm(ctx context.Context, hc *http.Client, endpoint string, form url.Values) (*TokenResponse, error) {
	debug.Logf("POST %s grant_type=%s", endpoint, form.Get("grant_type"))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	debug.Logf("token endpoint HTTP %d", resp.StatusCode)
	if resp.StatusCode >= 400 {
		debug.DumpBody("token error", body, 1024)
		return nil, fmt.Errorf("token endpoint HTTP %d: %s", resp.StatusCode, truncate(body, 400))
	}
	var tr TokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("parse token response: %w", err)
	}
	debug.Logf("token: expires_in=%d scope=%q has_refresh=%t", tr.ExpiresIn, tr.Scope, tr.RefreshToken != "")
	return &tr, nil
}

// Apply merges a TokenResponse into a Stored record (preserving the previous
// refresh token if the server didn't issue a new one).
func Apply(s *Stored, tr *TokenResponse) {
	s.AccessToken = tr.AccessToken
	if tr.RefreshToken != "" {
		s.RefreshToken = tr.RefreshToken
	}
	if tr.ExpiresIn > 0 {
		s.ExpiresAt = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	} else {
		s.ExpiresAt = time.Time{}
	}
	if tr.Scope != "" {
		s.Scope = tr.Scope
	}
}

func getJSON(ctx context.Context, hc *http.Client, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d from %s: %s", resp.StatusCode, url, truncate(body, 200))
	}
	return json.Unmarshal(body, out)
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "..."
}
