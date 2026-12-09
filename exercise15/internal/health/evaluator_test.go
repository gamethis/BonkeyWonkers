package health

import (
	"context"
	"errors"
	"testing"

	"bonkey-watchdog/internal/check"
	"bonkey-watchdog/internal/policy"
)

// fakeChecker passes or fails as told and records whether it ran.
type fakeChecker struct {
	ok  bool
	ran *bool
}

func (f fakeChecker) Check(context.Context) check.Result {
	*f.ran = true
	return check.Result{OK: f.ok, Detail: "fake"}
}

// fakeRegistry builds a fakeChecker whose result is the spec's Target:
// "pass" or "fail".
func fakeRegistry(ran *bool) check.Registry {
	return check.Registry{
		"fake": func(spec policy.CheckSpec) (check.Checker, error) {
			return fakeChecker{ok: spec.Target == "pass", ran: ran}, nil
		},
	}
}

type staticPolicy struct {
	p   policy.Policy
	err error
}

func (s staticPolicy) Get(context.Context) (policy.Policy, error) { return s.p, s.err }

func TestEvaluateDecisionTable(t *testing.T) {
	tests := []struct {
		name       string
		spec       policy.CheckSpec
		wantStatus string
		wantCode   int
	}{
		{
			name:       "disabled check is skipped",
			spec:       policy.CheckSpec{Name: "c", Type: "fake", Enabled: false, Target: "fail"},
			wantStatus: StatusSkipped,
		},
		{
			name:       "enabled passing check is healthy",
			spec:       policy.CheckSpec{Name: "c", Type: "fake", Enabled: true, Target: "pass"},
			wantStatus: StatusHealthy,
			wantCode:   200,
		},
		{
			name:       "enabled failing check is unhealthy",
			spec:       policy.CheckSpec{Name: "c", Type: "fake", Enabled: true, Target: "fail"},
			wantStatus: StatusUnhealthy,
			wantCode:   503,
		},
		{
			name:       "override on a failing check reports the override",
			spec:       policy.CheckSpec{Name: "c", Type: "fake", Enabled: true, Target: "fail", Override: 418},
			wantStatus: StatusOverridden,
			wantCode:   418,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ran bool
			e, err := NewEvaluator(staticPolicy{}, fakeRegistry(&ran))
			if err != nil {
				t.Fatal(err)
			}
			got := e.evaluate(context.Background(), tt.spec)
			if got.Status != tt.wantStatus || got.Code != tt.wantCode {
				t.Fatalf("evaluate() = %s/%d, want %s/%d", got.Status, got.Code, tt.wantStatus, tt.wantCode)
			}
		})
	}
}

func TestEvaluateAggregatesWorstCode(t *testing.T) {
	var ran bool
	p := policy.Policy{Node: "edge-07", Checks: []policy.CheckSpec{
		{Name: "a", Type: "fake", Enabled: true, Target: "pass"},
		{Name: "b", Type: "fake", Enabled: true, Target: "fail"},
		{Name: "c", Type: "fake", Enabled: false, Target: "fail"},
	}}
	e, err := NewEvaluator(staticPolicy{p: p}, fakeRegistry(&ran))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := e.Evaluate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Code != 503 || rep.Status != StatusUnhealthy {
		t.Fatalf("Evaluate() = %s/%d, want unhealthy/503", rep.Status, rep.Code)
	}
}

func TestEvaluatePropagatesPolicyError(t *testing.T) {
	var ran bool
	e, err := NewEvaluator(staticPolicy{err: errors.New("bucket unreachable")}, fakeRegistry(&ran))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Evaluate(context.Background()); err == nil {
		t.Fatal("expected Evaluate to return the policy error")
	}
}
