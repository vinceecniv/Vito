package cleanup

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"vito/internal/config"
)

// Warm opens the connection to the cleanup service while the user is still
// speaking, so the pass after the dictation finds it ready instead of paying
// DNS, TCP and TLS first. Go keeps an idle connection for 90 s; most
// dictations come further apart than that, so without this nearly every one
// started cold — 100–250 ms on the critical path.
//
// It sends a bare HEAD to the service's host through the same transport the
// cleaners use (both use http.DefaultTransport), carries no key and no text,
// and ignores the answer: only the open connection matters. Best effort.
func Warm(cfg config.Cleanup) {
	target := warmURL(cfg)
	if target == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
	if err != nil {
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body) // drained, so the connection goes back to the pool
	resp.Body.Close()
}

// warmURL is the root of the host the cleaner will call; empty for a service
// on this computer (nothing to gain) or an unusable URL.
func warmURL(cfg config.Cleanup) string {
	raw := "https://api.anthropic.com"
	if cfg.Provider == "openai" {
		raw = strings.TrimSpace(cfg.OpenAIBaseURL)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme != "https" {
		return ""
	}
	switch h := u.Hostname(); h {
	case "localhost", "127.0.0.1", "::1":
		return ""
	}
	return u.Scheme + "://" + u.Host + "/"
}
