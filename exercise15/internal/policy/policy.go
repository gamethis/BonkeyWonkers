// Package policy defines the health-check policy that operators publish for
// each node, and the sources it is loaded from.
//
// In production the policy lives in a cloud bucket; here it is a local JSON
// file. Either way the watchdog must assume the source can be briefly
// unavailable.
package policy

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// Policy is the full set of checks a node should run.
type Policy struct {
	Node   string      `json:"node"`
	Checks []CheckSpec `json:"checks"`
}

// CheckSpec describes one health check. Which fields matter depends on Type.
type CheckSpec struct {
	Name    string `json:"name"`
	Type    string `json:"type"` // e.g. "disk", "http"
	Enabled bool   `json:"enabled"`

	// Override, when non-zero, is the HTTP status operators want this check
	// to report regardless of what the check itself would say. It is how a
	// node is drained for maintenance (e.g. override: 503).
	Override int `json:"override,omitempty"`

	Target         string  `json:"target,omitempty"`           // URL or host:port
	Path           string  `json:"path,omitempty"`             // filesystem path
	MaxUsedPercent float64 `json:"max_used_percent,omitempty"` // disk threshold
	TimeoutMS      int     `json:"timeout_ms,omitempty"`       // per-check timeout
}

// Source loads the current policy.
type Source interface {
	Load(ctx context.Context) (Policy, error)
}

// FileSource reads the policy from a JSON file on every Load.
type FileSource struct {
	Path string
}

// Load reads and decodes the policy file.
func (s FileSource) Load(_ context.Context) (Policy, error) {
	raw, err := os.ReadFile(s.Path)
	if err != nil {
		return Policy{}, fmt.Errorf("read policy: %w", err)
	}
	var p Policy
	if err := json.Unmarshal(raw, &p); err != nil {
		return Policy{}, fmt.Errorf("decode policy %s: %w", s.Path, err)
	}
	return p, nil
}
