// Package debug provides a process-wide --debug switch and helpers for
// emitting verbose diagnostic output to stderr. Output is intended for
// humans investigating problems, not for machine consumption.
package debug

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

var enabled atomic.Bool

// SetEnabled toggles debug output for the current process.
func SetEnabled(on bool) { enabled.Store(on) }

// Enabled reports whether debug output is on.
func Enabled() bool { return enabled.Load() }

const prefix = "[debug] "

// Logf prints a debug line to stderr if --debug is on.
func Logf(format string, args ...any) {
	if !enabled.Load() {
		return
	}
	msg := fmt.Sprintf(format, args...)
	if !strings.HasSuffix(msg, "\n") {
		msg += "\n"
	}
	fmt.Fprint(os.Stderr, prefix, msg)
}

// DumpHeaders writes headers to stderr with Authorization redacted.
func DumpHeaders(label string, h http.Header) {
	if !enabled.Load() {
		return
	}
	fmt.Fprintf(os.Stderr, "%s%s headers:\n", prefix, label)
	for k, vs := range h {
		val := strings.Join(vs, ", ")
		if strings.EqualFold(k, "Authorization") {
			val = redactBearer(val)
		} else if strings.EqualFold(k, "Cookie") || strings.EqualFold(k, "Set-Cookie") {
			val = "<redacted>"
		}
		fmt.Fprintf(os.Stderr, "%s  %s: %s\n", prefix, k, val)
	}
}

// DumpBody prints up to maxBytes of body to stderr; safe to call with nil.
func DumpBody(label string, body []byte, maxBytes int) {
	if !enabled.Load() || len(body) == 0 {
		return
	}
	preview := body
	suffix := ""
	if len(preview) > maxBytes {
		preview = preview[:maxBytes]
		suffix = fmt.Sprintf("... (truncated, %d bytes total)", len(body))
	}
	fmt.Fprintf(os.Stderr, "%s%s body:\n%s%s%s\n", prefix, label, indent(string(preview), prefix+"  "), suffix, "")
}

// CopyToStderr returns an io.Writer that mirrors writes to debug stderr,
// useful for tee-ing streamed responses. Returns io.Discard if debug is off.
func CopyToStderr(label string) io.Writer {
	if !enabled.Load() {
		return io.Discard
	}
	return &teeWriter{label: label}
}

type teeWriter struct {
	label string
	mid   bool
}

func (t *teeWriter) Write(p []byte) (int, error) {
	for _, line := range splitKeepNewline(string(p)) {
		if !t.mid {
			fmt.Fprintf(os.Stderr, "%s%s: ", prefix, t.label)
		}
		fmt.Fprint(os.Stderr, line)
		t.mid = !strings.HasSuffix(line, "\n")
	}
	return len(p), nil
}

func splitKeepNewline(s string) []string {
	var out []string
	for {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			if s != "" {
				out = append(out, s)
			}
			return out
		}
		out = append(out, s[:i+1])
		s = s[i+1:]
	}
}

func redactBearer(v string) string {
	if !strings.HasPrefix(strings.ToLower(v), "bearer ") {
		return "<redacted>"
	}
	tok := strings.TrimSpace(v[len("bearer "):])
	if len(tok) <= 8 {
		return "Bearer <redacted>"
	}
	return fmt.Sprintf("Bearer %s...%s (%d chars)", tok[:4], tok[len(tok)-4:], len(tok))
}

func indent(s, pre string) string {
	if s == "" {
		return s
	}
	parts := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, p := range parts {
		parts[i] = pre + p
	}
	return strings.Join(parts, "\n")
}
