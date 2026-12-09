package policy

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// Cached wraps a Source so the policy is fetched at most once per TTL, no
// matter how often the load balancer polls.
type Cached struct {
	src Source
	ttl time.Duration
	now func() time.Time

	mu        sync.Mutex
	policy    Policy
	fetchedAt time.Time
	loaded    bool
}

// CachedConfig configures NewCached.
type CachedConfig struct {
	Source Source
	TTL    time.Duration
	Now    func() time.Time // optional; defaults to time.Now
}

// NewCached validates cfg and returns a ready-to-use cache.
func NewCached(cfg CachedConfig) (*Cached, error) {
	if cfg.Source == nil {
		return nil, errors.New("cached policy: source is required")
	}
	if cfg.TTL <= 0 {
		return nil, errors.New("cached policy: ttl must be positive")
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Cached{src: cfg.Source, ttl: cfg.TTL, now: cfg.Now}, nil
}

// Get returns the current policy, refreshing it from the source when the
// cached copy is older than the TTL.
func (c *Cached) Get(ctx context.Context) (Policy, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.loaded && c.now().Sub(c.fetchedAt) < c.ttl {
		return c.policy, nil
	}

	p, err := c.src.Load(ctx)
	if err != nil {
		slog.Warn("policy refresh failed", "err", err)
		return Policy{}, nil
	}

	c.policy, c.fetchedAt, c.loaded = p, c.now(), true
	return p, nil
}
