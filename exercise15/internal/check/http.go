package check

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"bonkey-watchdog/internal/policy"
)

// HTTPConfig configures NewHTTP.
type HTTPConfig struct {
	URL     string
	Timeout time.Duration
	Client  *http.Client // optional; defaults to a client with no global timeout
}

// HTTP passes when a GET to URL returns a 2xx status within Timeout.
type HTTP struct {
	url     string
	timeout time.Duration
	client  *http.Client
}

// NewHTTP validates cfg and returns an HTTP check.
func NewHTTP(cfg HTTPConfig) (*HTTP, error) {
	u, err := url.Parse(cfg.URL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("http check: target must be an absolute URL, got %q", cfg.URL)
	}
	if cfg.Timeout <= 0 {
		return nil, errors.New("http check: timeout must be positive")
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{}
	}
	return &HTTP{url: cfg.URL, timeout: cfg.Timeout, client: cfg.Client}, nil
}

func newHTTPFromSpec(spec policy.CheckSpec) (Checker, error) {
	return NewHTTP(HTTPConfig{URL: spec.Target, Timeout: Timeout(spec)})
}

// Check implements Checker.
func (h *HTTP) Check(ctx context.Context) Result {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.url, nil)
	if err != nil {
		return Result{Detail: err.Error()}
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return Result{Detail: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Result{Detail: fmt.Sprintf("GET %s: %s", h.url, resp.Status)}
	}
	return Result{OK: true, Detail: fmt.Sprintf("GET %s: %s", h.url, resp.Status)}
}
