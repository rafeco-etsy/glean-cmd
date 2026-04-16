package client

import (
	"bufio"
	"context"
	"encoding/json"
	"io"

	"github.com/rafeco/glean-cmd/internal/debug"
)

type ChatRequest struct {
	Messages    []ChatMessage `json:"messages"`
	ChatID      string        `json:"chatId,omitempty"`
	SaveChat    bool          `json:"saveChat,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
	AgentConfig *AgentConfig  `json:"agentConfig,omitempty"`
	TimeoutMS   int           `json:"timeoutMillis,omitempty"`
}

type AgentConfig struct {
	Agent string `json:"agent,omitempty"`
	Mode  string `json:"mode,omitempty"`
}

type ChatMessage struct {
	Author      string         `json:"author,omitempty"` // USER | GLEAN_AI
	MessageType string         `json:"messageType,omitempty"`
	Fragments   []ChatFragment `json:"fragments,omitempty"`
	MessageID   string         `json:"messageId,omitempty"`
	Ts          string         `json:"ts,omitempty"`
}

type ChatFragment struct {
	Text     string          `json:"text,omitempty"`
	Citation json.RawMessage `json:"citation,omitempty"`
}

type ChatResponse struct {
	Messages        []ChatMessage `json:"messages,omitempty"`
	ChatID          string        `json:"chatId,omitempty"`
	FollowUpPrompts []string      `json:"followUpPrompts,omitempty"`
	BackendTimeMS   int64         `json:"backendTimeMillis,omitempty"`
}

// UserMessage is a small constructor for the common case.
func UserMessage(text string) ChatMessage {
	return ChatMessage{
		Author:      "USER",
		MessageType: "CONTENT",
		Fragments:   []ChatFragment{{Text: text}},
	}
}

// Chat performs a non-streaming chat call.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	req.Stream = false
	var out ChatResponse
	if err := c.post(ctx, "chat", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ChatStream performs a streaming chat call. The handler is invoked for each
// NDJSON ChatResponse object the server sends. Returning a non-nil error from
// the handler aborts the stream.
func (c *Client) ChatStream(ctx context.Context, req ChatRequest, handler func(*ChatResponse) error) error {
	req.Stream = true
	resp, err := c.postRaw(ctx, "chat", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodeNDJSON(resp.Body, handler)
}

func decodeNDJSON(r io.Reader, handler func(*ChatResponse) error) error {
	if debug.Enabled() {
		r = io.TeeReader(r, debug.CopyToStderr("ndjson"))
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var cr ChatResponse
		if err := json.Unmarshal(line, &cr); err != nil {
			debug.Logf("ndjson: skipping unparsable line (%d bytes): %v", len(line), err)
			continue
		}
		if err := handler(&cr); err != nil {
			return err
		}
	}
	return sc.Err()
}
