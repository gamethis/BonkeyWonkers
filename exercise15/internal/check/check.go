// Package check implements the individual health checks a policy can ask for.
//
// Every check type implements Checker. The Registry maps a policy's "type"
// string to a constructor, so adding a check type never requires touching
// the evaluator or the HTTP API.
package check

import (
	"context"
	"fmt"
	"time"

	"bonkey-watchdog/internal/policy"
)

// DefaultTimeout bounds a check when its spec sets no timeout_ms.
const DefaultTimeout = time.Second

// Result is the outcome of running one check.
type Result struct {
	OK     bool
	Detail string
}

// Checker runs one health check. Implementations must honor ctx: the
// evaluator gives every check a deadline.
type Checker interface {
	Check(ctx context.Context) Result
}

// Builder turns a policy spec into a Checker, validating the spec first.
type Builder func(spec policy.CheckSpec) (Checker, error)

// Registry maps a check type (CheckSpec.Type) to its Builder.
type Registry map[string]Builder

// DefaultRegistry returns the check types the watchdog supports.
func DefaultRegistry() Registry {
	return Registry{
		"disk": newDiskFromSpec,
		"http": newHTTPFromSpec,
	}
}

// Build constructs the Checker for spec.
func (r Registry) Build(spec policy.CheckSpec) (Checker, error) {
	b, ok := r[spec.Type]
	if !ok {
		return nil, fmt.Errorf("unknown check type %q", spec.Type)
	}
	return b(spec)
}

// Timeout returns the spec's timeout, or DefaultTimeout when unset.
func Timeout(spec policy.CheckSpec) time.Duration {
	if spec.TimeoutMS <= 0 {
		return DefaultTimeout
	}
	return time.Duration(spec.TimeoutMS) * time.Millisecond
}
