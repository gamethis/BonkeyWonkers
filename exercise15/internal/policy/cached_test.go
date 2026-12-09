package policy

import (
	"context"
	"testing"
	"time"
)

// fakeSource returns whatever policy/err it holds and counts calls.
type fakeSource struct {
	policy Policy
	err    error
	calls  int
}

func (f *fakeSource) Load(context.Context) (Policy, error) {
	f.calls++
	return f.policy, f.err
}

// fakeClock is a controllable clock for TTL tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestCache(t *testing.T, src Source, clk *fakeClock) *Cached {
	t.Helper()
	c, err := NewCached(CachedConfig{Source: src, TTL: time.Second, Now: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCachedServesWithinTTL(t *testing.T) {
	src := &fakeSource{policy: Policy{Node: "edge-07"}}
	clk := &fakeClock{t: time.Unix(0, 0)}
	c := newTestCache(t, src, clk)

	for i := 0; i < 3; i++ {
		p, err := c.Get(context.Background())
		if err != nil || p.Node != "edge-07" {
			t.Fatalf("Get() = %+v, %v", p, err)
		}
	}
	if src.calls != 1 {
		t.Fatalf("source called %d times within TTL, want 1", src.calls)
	}
}

func TestCachedRefreshesAfterTTL(t *testing.T) {
	src := &fakeSource{policy: Policy{Node: "edge-07"}}
	clk := &fakeClock{t: time.Unix(0, 0)}
	c := newTestCache(t, src, clk)

	_, _ = c.Get(context.Background())
	src.policy = Policy{Node: "edge-08"}
	clk.Advance(2 * time.Second)

	p, err := c.Get(context.Background())
	if err != nil || p.Node != "edge-08" {
		t.Fatalf("after TTL Get() = %+v, %v; want refreshed policy", p, err)
	}
}

func TestNewCachedValidates(t *testing.T) {
	if _, err := NewCached(CachedConfig{TTL: time.Second}); err == nil {
		t.Error("expected error for missing source")
	}
	if _, err := NewCached(CachedConfig{Source: &fakeSource{}}); err == nil {
		t.Error("expected error for zero TTL")
	}
}
