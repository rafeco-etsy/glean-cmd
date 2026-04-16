package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/rafeco/glean-cmd/internal/auth"
	"github.com/rafeco/glean-cmd/internal/client"
)

// Config holds resolved Glean endpoint plus a TokenSource for the REST client.
type Config struct {
	ServerURL   string
	TokenSource client.TokenSource
	// AuthMethod is "api-token" or "oauth", for diagnostic output.
	AuthMethod string
}

// Load reads configuration from environment variables and the on-disk OAuth
// token store.
//
// Required: GLEAN_SERVER_URL  (e.g. https://your-instance-be.glean.com).
//   GLEAN_INSTANCE is accepted as a fallback ("foo" → "https://foo-be.glean.com").
//
// Auth precedence:
//   1. GLEAN_API_TOKEN env var (CI/scripting).
//   2. OAuth tokens previously saved by `glean login`.
func Load() (Config, error) {
	cfg := Config{
		ServerURL: strings.TrimSpace(os.Getenv("GLEAN_SERVER_URL")),
	}
	if cfg.ServerURL == "" {
		if inst := strings.TrimSpace(os.Getenv("GLEAN_INSTANCE")); inst != "" {
			cfg.ServerURL = fmt.Sprintf("https://%s-be.glean.com", inst)
		}
	}
	if cfg.ServerURL == "" {
		return cfg, errors.New("missing required env var: GLEAN_SERVER_URL (e.g. https://your-instance-be.glean.com)")
	}
	u, err := url.Parse(cfg.ServerURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return cfg, errors.New("GLEAN_SERVER_URL must be a full URL, e.g. https://your-instance-be.glean.com")
	}
	cfg.ServerURL = strings.TrimRight(cfg.ServerURL, "/")

	if tok := strings.TrimSpace(os.Getenv("GLEAN_API_TOKEN")); tok != "" {
		cfg.TokenSource = client.StaticToken(tok)
		cfg.AuthMethod = "api-token"
		return cfg, nil
	}

	// Fall back to OAuth tokens. We don't load them eagerly; the TokenSource
	// will load + refresh on the first request and surface a clear error if
	// the user hasn't run `glean login` yet.
	cfg.TokenSource = auth.NewOAuthSource(cfg.ServerURL)
	cfg.AuthMethod = "oauth"
	return cfg, nil
}
