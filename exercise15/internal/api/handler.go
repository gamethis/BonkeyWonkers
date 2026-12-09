// Package api exposes the watchdog's health report over HTTP.
//
// The handler only translates between HTTP and the health package: it holds
// no health-decision logic of its own.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"bonkey-watchdog/internal/health"
)

// Evaluator produces a health report. *health.Evaluator implements it.
type Evaluator interface {
	Evaluate(ctx context.Context) (health.Report, error)
}

// NewHandler returns the watchdog's HTTP routes.
//
//	GET /api/health          whole-node report (what the load balancer polls)
//	GET /api/health/{name}   report for a single check
func NewHandler(e Evaluator) (http.Handler, error) {
	if e == nil {
		return nil, errors.New("api: evaluator is required")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		rep, err := e.Evaluate(r.Context())
		if err != nil {
			writePolicyUnavailable(w, err)
			return
		}
		writeJSON(w, rep.Code, rep)
	})
	mux.HandleFunc("GET /api/health/{name}", func(w http.ResponseWriter, r *http.Request) {
		rep, err := e.Evaluate(r.Context())
		if err != nil {
			writePolicyUnavailable(w, err)
			return
		}
		name := r.PathValue("name")
		for _, c := range rep.Checks {
			if c.Name == name {
				code := c.Code
				if code == 0 { // skipped checks carry no code of their own
					code = http.StatusOK
				}
				writeJSON(w, code, c)
				return
			}
		}
		http.Error(w, "no such check: "+name, http.StatusNotFound)
	})
	return mux, nil
}

func writePolicyUnavailable(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{
		"status": health.StatusUnhealthy,
		"error":  "policy unavailable: " + err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "err", err)
	}
}
