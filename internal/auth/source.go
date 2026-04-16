package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// OAuthSource is a TokenSource backed by a persistent token file. It refreshes
// the access token using the stored refresh token when it nears expiry.
type OAuthSource struct {
	serverURL string

	mu      sync.Mutex
	stored  *Stored
	hc      *http.Client
	md      *Metadata // lazily discovered
}

func NewOAuthSource(serverURL string) *OAuthSource {
	return &OAuthSource{
		serverURL: serverURL,
		hc:        &http.Client{Timeout: 30 * time.Second},
	}
}

// Token returns a valid access token, refreshing if needed. Caller is the
// REST client; this is invoked once per request.
func (s *OAuthSource) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stored == nil {
		st, err := Load(s.serverURL)
		if err != nil {
			return "", fmt.Errorf("no saved credentials for %s — run `glean login`", s.serverURL)
		}
		s.stored = st
	}

	if !s.stored.Expired(30 * time.Second) {
		return s.stored.AccessToken, nil
	}
	if s.stored.RefreshToken == "" {
		return "", errors.New("access token expired and no refresh token available — run `glean login`")
	}

	if s.md == nil {
		md, err := Discover(ctx, s.hc, s.serverURL)
		if err != nil {
			return "", err
		}
		s.md = md
	}

	tr, err := RefreshTokens(ctx, s.hc, s.md, s.stored.ClientID, s.stored.RefreshToken)
	if err != nil {
		return "", fmt.Errorf("refresh token failed (try `glean login`): %w", err)
	}
	Apply(s.stored, tr)
	if err := Save(s.stored); err != nil {
		return "", fmt.Errorf("save refreshed tokens: %w", err)
	}
	return s.stored.AccessToken, nil
}
