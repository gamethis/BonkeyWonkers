// Package health turns the current policy into a health report: it decides,
// for every check in the policy, whether to skip it, override it, or run it.
//
// The rules are the decision table in exercise15/README.md. This package is
// the only place they are implemented.
package health

import (
	"context"
	"errors"
	"net/http"

	"bonkey-watchdog/internal/check"
	"bonkey-watchdog/internal/policy"
)

// Status values reported per check and for the node as a whole.
const (
	StatusHealthy    = "healthy"
	StatusUnhealthy  = "unhealthy"
	StatusOverridden = "overridden"
	StatusSkipped    = "skipped"
)

// PolicyGetter returns the policy to evaluate. *policy.Cached implements it.
type PolicyGetter interface {
	Get(ctx context.Context) (policy.Policy, error)
}

// CheckReport is the outcome for one check.
type CheckReport struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Code   int    `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Report is the outcome for the whole node.
type Report struct {
	Node   string        `json:"node"`
	Status string        `json:"status"`
	Code   int           `json:"code"`
	Checks []CheckReport `json:"checks"`
}

// Evaluator runs the checks in the current policy.
type Evaluator struct {
	policies PolicyGetter
	registry check.Registry
}

// NewEvaluator validates its dependencies and returns an Evaluator.
func NewEvaluator(policies PolicyGetter, registry check.Registry) (*Evaluator, error) {
	if policies == nil {
		return nil, errors.New("evaluator: policy getter is required")
	}
	if len(registry) == 0 {
		return nil, errors.New("evaluator: check registry is empty")
	}
	return &Evaluator{policies: policies, registry: registry}, nil
}

// Evaluate runs every check in the current policy. It returns an error only
// when no policy could be obtained.
func (e *Evaluator) Evaluate(ctx context.Context) (Report, error) {
	p, err := e.policies.Get(ctx)
	if err != nil {
		return Report{}, err
	}

	rep := Report{Node: p.Node, Status: StatusHealthy, Code: http.StatusOK, Checks: []CheckReport{}}
	for _, spec := range p.Checks {
		cr := e.evaluate(ctx, spec)
		rep.Checks = append(rep.Checks, cr)
		if cr.Status != StatusSkipped && cr.Code > rep.Code {
			rep.Code = cr.Code
		}
	}
	if rep.Code >= 300 {
		rep.Status = StatusUnhealthy
	}
	return rep, nil
}

// evaluate applies the decision table to a single check.
func (e *Evaluator) evaluate(ctx context.Context, spec policy.CheckSpec) CheckReport {
	cr := CheckReport{Name: spec.Name, Type: spec.Type}

	if !spec.Enabled {
		cr.Status = StatusSkipped
		return cr
	}

	c, err := e.registry.Build(spec)
	if err != nil {
		cr.Status, cr.Code, cr.Detail = StatusUnhealthy, http.StatusServiceUnavailable, err.Error()
		return cr
	}

	ctx, cancel := context.WithTimeout(ctx, check.Timeout(spec))
	defer cancel()
	res := c.Check(ctx)
	cr.Detail = res.Detail

	switch {
	case res.OK:
		cr.Status, cr.Code = StatusHealthy, http.StatusOK
	case spec.Override != 0:
		cr.Status, cr.Code = StatusOverridden, spec.Override
	default:
		cr.Status, cr.Code = StatusUnhealthy, http.StatusServiceUnavailable
	}
	return cr
}
