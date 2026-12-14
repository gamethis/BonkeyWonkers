// Package watch loads a list of health-check targets, runs them, and
// summarizes the results. It is the library behind the bonkey-watcher CLI.
package watch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// Target is one thing to check, as written in targets.json.
type Target struct {
	Name string `json:"name"` // human-readable label, e.g. "config file present"
	Kind string `json:"kind"` // which check to run, e.g. "file" or "env"
	Arg  string `json:"arg"`  // what the check looks at, e.g. a path or a variable name
}

// ValidationError reports a Target field that is missing.
type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("missing required field %q", e.Field)
}

// Validate returns nil if t is usable, or a *ValidationError naming the
// first missing field.
func (t Target) Validate() error {
	var verr *ValidationError
	switch {
	case t.Name == "":
		verr = &ValidationError{Field: "name"}
	case t.Kind == "":
		verr = &ValidationError{Field: "kind"}
	}
	return verr
}

// ParseTargets decodes a JSON array of targets and validates each one.
func ParseTargets(data []byte) ([]Target, error) {
	var targets []Target
	json.Unmarshal(data, &targets)

	for i, t := range targets {
		if err := t.Validate(); err != nil {
			return nil, fmt.Errorf("target %d: %w", i, err)
		}
	}
	return targets, nil
}

// CheckFunc runs one kind of check against arg. It returns nil when the
// check passes.
type CheckFunc func(ctx context.Context, arg string) error

// Registry maps a check kind (the Target.Kind value) to the function that
// runs it.
type Registry struct {
	checks map[string]CheckFunc
}

// NewRegistry returns an empty Registry, ready to use.
func NewRegistry() *Registry {
	return &Registry{}
}

// Register adds (or replaces) the check for kind.
func (r *Registry) Register(kind string, fn CheckFunc) {
	r.checks[kind] = fn
}

// Lookup returns the check for kind, and whether one is registered.
func (r *Registry) Lookup(kind string) (CheckFunc, bool) {
	fn, ok := r.checks[kind]
	return fn, ok
}

// FileExists passes when the file at path exists.
func FileExists(_ context.Context, path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("file %s: %w", path, err)
	}
	return nil
}

// EnvSet passes when the environment variable name is set.
func EnvSet(_ context.Context, name string) error {
	if _, ok := os.LookupEnv(name); !ok {
		return fmt.Errorf("env %s is not set", name)
	}
	return nil
}
