package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rafeco/glean-cmd/internal/client"
	"github.com/rafeco/glean-cmd/internal/config"
	"github.com/rafeco/glean-cmd/internal/sessions"
	"github.com/spf13/cobra"
)

var (
	chatPromptFile string
	chatSession    string
	chatNew        bool
	chatStream     bool
)

var chatCmd = &cobra.Command{
	Use:   "chat [prompt]",
	Short: "Chat with the Glean Assistant",
	Long: `Chat with Glean. The prompt comes from (in order):
  1. Positional arguments    : glean chat "tell me about X"
  2. --file / -f             : glean chat -f prompt.md
  3. Stdin (if piped)        : echo "..." | glean chat

Without --session the conversation is one-shot. Pass --session NAME to continue
the same chat across invocations; --new starts a fresh chatId for that name.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		prompt, err := readPrompt(args)
		if err != nil {
			return err
		}
		if strings.TrimSpace(prompt) == "" {
			return fmt.Errorf("empty prompt")
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		c := client.New(cfg.ServerURL, cfg.TokenSource)

		var session *sessions.Session
		chatID := ""
		if chatSession != "" {
			if !chatNew {
				session, err = sessions.Load(cfg.ServerURL, chatSession)
				if err != nil {
					return err
				}
				if session != nil {
					chatID = session.ChatID
				}
			}
			if session == nil {
				session = &sessions.Session{Name: chatSession, ServerURL: cfg.ServerURL}
			}
		}

		req := client.ChatRequest{
			Messages: []client.ChatMessage{client.UserMessage(prompt)},
			ChatID:   chatID,
			SaveChat: chatSession != "",
		}

		ctx := context.Background()

		if jsonOutput || !chatStream {
			resp, err := c.Chat(ctx, req)
			if err != nil {
				return err
			}
			if jsonOutput {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				if err := enc.Encode(resp); err != nil {
					return err
				}
			} else {
				fmt.Println(strings.TrimRight(extractText(resp.Messages), "\n"))
			}
			persistSession(session, resp.ChatID)
			return nil
		}

		// Streaming text. Each NDJSON event carries one incremental fragment
		// (often a single character) — just print fragment.text as it arrives.
		var lastChatID string
		out := bufio.NewWriter(os.Stdout)
		err = c.ChatStream(ctx, req, func(cr *client.ChatResponse) error {
			if cr.ChatID != "" {
				lastChatID = cr.ChatID
			}
			for _, m := range cr.Messages {
				if m.Author != "GLEAN_AI" {
					continue
				}
				if m.MessageType != "" && m.MessageType != "CONTENT" {
					continue
				}
				for _, f := range m.Fragments {
					if f.Text != "" {
						out.WriteString(f.Text)
					}
				}
			}
			out.Flush()
			return nil
		})
		if err != nil {
			fmt.Println()
			return err
		}
		fmt.Println()
		persistSession(session, lastChatID)
		return nil
	},
}

func readPrompt(args []string) (string, error) {
	if len(args) > 0 {
		return strings.Join(args, " "), nil
	}
	if chatPromptFile != "" {
		var b []byte
		var err error
		if chatPromptFile == "-" {
			b, err = io.ReadAll(os.Stdin)
		} else {
			b, err = os.ReadFile(chatPromptFile)
		}
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	// Auto-detect piped stdin.
	stat, _ := os.Stdin.Stat()
	if stat != nil && (stat.Mode()&os.ModeCharDevice) == 0 {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return "", fmt.Errorf("no prompt provided (pass as argument, via --file, or pipe to stdin)")
}

func messageText(m client.ChatMessage) string {
	var sb strings.Builder
	for _, f := range m.Fragments {
		sb.WriteString(f.Text)
	}
	return sb.String()
}

func extractText(msgs []client.ChatMessage) string {
	var sb strings.Builder
	for _, m := range msgs {
		if m.Author != "GLEAN_AI" {
			continue
		}
		if m.MessageType != "" && m.MessageType != "CONTENT" {
			continue
		}
		sb.WriteString(messageText(m))
	}
	return sb.String()
}

func persistSession(s *sessions.Session, chatID string) {
	if s == nil || chatID == "" {
		return
	}
	s.ChatID = chatID
	if err := sessions.Save(s); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to save session: %v\n", err)
	}
}

func init() {
	chatCmd.Flags().StringVarP(&chatPromptFile, "file", "f", "", "Read prompt from file (use - for stdin)")
	chatCmd.Flags().StringVar(&chatSession, "session", "", "Continue or create a named chat session")
	chatCmd.Flags().BoolVar(&chatNew, "new", false, "With --session, start a fresh chat instead of resuming")
	chatCmd.Flags().BoolVar(&chatStream, "stream", false, "Stream the reply token-by-token (default: buffer the full reply)")
	rootCmd.AddCommand(chatCmd)
}
