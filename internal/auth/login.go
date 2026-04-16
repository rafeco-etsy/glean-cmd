package auth

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// LoginOptions configures the interactive login flow.
type LoginOptions struct {
	ServerURL string
	Scopes    []string // defaults to DefaultScopes
	OpenBrowser bool   // defaults to true
	Out         io.Writer // user-facing messages (defaults to os.Stderr at the call site)
}

// Login runs the full discovery → registration → loopback PKCE → token exchange
// flow and persists the result. Returns the saved Stored record.
func Login(ctx context.Context, opts LoginOptions) (*Stored, error) {
	if opts.ServerURL == "" {
		return nil, errors.New("server URL is required")
	}
	scopes := opts.Scopes
	if len(scopes) == 0 {
		scopes = DefaultScopes
	}

	hc := &http.Client{Timeout: 30 * time.Second}

	logf := func(format string, args ...any) {
		if opts.Out != nil {
			fmt.Fprintf(opts.Out, format, args...)
		}
	}

	logf("Discovering OAuth endpoints at %s ...\n", opts.ServerURL)
	md, err := Discover(ctx, hc, opts.ServerURL)
	if err != nil {
		return nil, err
	}

	// Reuse a previously registered client_id if we already have one for this host.
	existing, _ := Load(opts.ServerURL)
	clientID := ""
	if existing != nil {
		clientID = existing.ClientID
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen on loopback: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/callback", port)

	if clientID == "" {
		logf("Registering OAuth client ...\n")
		clientID, err = Register(ctx, hc, md, redirectURI)
		if err != nil {
			listener.Close()
			return nil, err
		}
	}

	pkce, err := NewPKCE()
	if err != nil {
		listener.Close()
		return nil, err
	}
	state, err := RandomState()
	if err != nil {
		listener.Close()
		return nil, err
	}
	authURL := AuthorizeURL(md, clientID, redirectURI, state, pkce, scopes)

	type result struct {
		code string
		err  error
	}
	resultCh := make(chan result, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if e := q.Get("error"); e != "" {
			desc := q.Get("error_description")
			writeCallbackPage(w, false, e+": "+desc)
			resultCh <- result{err: fmt.Errorf("authorization error: %s: %s", e, desc)}
			return
		}
		if got := q.Get("state"); got != state {
			writeCallbackPage(w, false, "state mismatch")
			resultCh <- result{err: errors.New("state mismatch in callback")}
			return
		}
		code := q.Get("code")
		if code == "" {
			writeCallbackPage(w, false, "missing code")
			resultCh <- result{err: errors.New("callback missing code")}
			return
		}
		writeCallbackPage(w, true, "")
		resultCh <- result{code: code}
	})

	srv := &http.Server{Handler: mux}
	go srv.Serve(listener)
	defer srv.Close()

	logf("Opening browser to log in:\n  %s\n", authURL)
	if opts.OpenBrowser {
		_ = openBrowser(authURL)
	}

	var got result
	select {
	case got = <-resultCh:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(5 * time.Minute):
		return nil, errors.New("timed out waiting for browser callback after 5 minutes")
	}
	if got.err != nil {
		return nil, got.err
	}

	logf("Exchanging authorization code ...\n")
	tr, err := ExchangeCode(ctx, hc, md, clientID, got.code, redirectURI, pkce.Verifier)
	if err != nil {
		return nil, err
	}

	stored := &Stored{
		ServerURL: strings.TrimRight(opts.ServerURL, "/"),
		ClientID:  clientID,
	}
	Apply(stored, tr)
	if err := Save(stored); err != nil {
		return nil, fmt.Errorf("save tokens: %w", err)
	}
	logf("Saved credentials to %s\n", Path(stored.ServerURL))
	return stored, nil
}

func openBrowser(url string) error {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}
	return exec.Command(cmd, args...).Start()
}

func writeCallbackPage(w http.ResponseWriter, ok bool, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if ok {
		_, _ = io.WriteString(w, `<!doctype html><html><body style="font-family:system-ui;padding:2rem">
<h2>Signed in to Glean</h2>
<p>You can close this tab and return to your terminal.</p>
</body></html>`)
		return
	}
	_, _ = io.WriteString(w, `<!doctype html><html><body style="font-family:system-ui;padding:2rem">
<h2>Sign-in failed</h2>
<pre>`+html.EscapeString(msg)+`</pre>
</body></html>`)
}
