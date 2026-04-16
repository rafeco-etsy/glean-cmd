// Package auth handles OAuth client registration, token persistence, and
// access-token refresh against a Glean instance.
package auth

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Stored is what we persist to disk per Glean instance.
type Stored struct {
	ServerURL    string    `json:"server_url"`
	ClientID     string    `json:"client_id"`
	AccessToken  string    `json:"access_token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitempty"`
	Scope        string    `json:"scope,omitempty"`
}

// Expired returns true if the access token is missing or within `skew` of
// expiry.
func (s *Stored) Expired(skew time.Duration) bool {
	if s.AccessToken == "" {
		return true
	}
	if s.ExpiresAt.IsZero() {
		return false // unknown lifetime; assume valid until server says otherwise
	}
	return time.Now().Add(skew).After(s.ExpiresAt)
}

// pathFor returns the on-disk path for this server URL's token file.
// Files live under $XDG_CONFIG_HOME/glean/<host>.json (default ~/.config/glean/).
func pathFor(serverURL string) (string, error) {
	u, err := url.Parse(serverURL)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid server URL: %q", serverURL)
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	dir = filepath.Join(dir, "glean")
	host := strings.ReplaceAll(u.Host, ":", "_")
	return filepath.Join(dir, host+".json"), nil
}

func Load(serverURL string) (*Stored, error) {
	p, err := pathFor(serverURL)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var s Stored
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	return &s, nil
}

func Save(s *Stored) error {
	p, err := pathFor(s.ServerURL)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	// Write atomically with restrictive perms.
	tmp, err := os.CreateTemp(filepath.Dir(p), ".glean-*.json")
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

func Delete(serverURL string) error {
	p, err := pathFor(serverURL)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Path returns the on-disk location for a server's token file (for messages).
func Path(serverURL string) string {
	p, _ := pathFor(serverURL)
	return p
}
