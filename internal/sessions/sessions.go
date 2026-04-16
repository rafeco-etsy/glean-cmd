// Package sessions persists a name -> Glean chatId mapping so subsequent
// `glean chat --session NAME` calls continue the same conversation.
package sessions

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Session struct {
	Name      string    `json:"name"`
	ServerURL string    `json:"server_url"`
	ChatID    string    `json:"chat_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

var nameRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func validName(name string) error {
	if !nameRE.MatchString(name) {
		return fmt.Errorf("session name must match %s", nameRE)
	}
	return nil
}

func dirFor(serverURL string) (string, error) {
	u, err := url.Parse(serverURL)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid server URL: %q", serverURL)
	}
	root := os.Getenv("XDG_CONFIG_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		root = filepath.Join(home, ".config")
	}
	host := strings.ReplaceAll(u.Host, ":", "_")
	return filepath.Join(root, "glean", "sessions", host), nil
}

func pathFor(serverURL, name string) (string, error) {
	if err := validName(name); err != nil {
		return "", err
	}
	d, err := dirFor(serverURL)
	if err != nil {
		return "", err
	}
	return filepath.Join(d, name+".json"), nil
}

// Load returns the session record for (serverURL, name), or nil if it doesn't
// exist. A non-nil error indicates a corrupt file or filesystem problem.
func Load(serverURL, name string) (*Session, error) {
	p, err := pathFor(serverURL, name)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	return &s, nil
}

func Save(s *Session) error {
	p, err := pathFor(s.ServerURL, s.Name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	s.UpdatedAt = time.Now()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".session-*.json")
	if err != nil {
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func Delete(serverURL, name string) error {
	p, err := pathFor(serverURL, name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
