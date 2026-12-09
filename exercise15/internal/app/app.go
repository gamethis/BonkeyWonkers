// Package app is the watchdog's composition root: the one place that
// constructs every dependency and wires them together.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"bonkey-watchdog/internal/api"
	"bonkey-watchdog/internal/check"
	"bonkey-watchdog/internal/config"
	"bonkey-watchdog/internal/health"
	"bonkey-watchdog/internal/policy"
)

// Run serves the watchdog API until ctx is canceled.
func Run(ctx context.Context, cfg config.Config) error {
	policies, err := policy.NewCached(policy.CachedConfig{
		Source: policy.FileSource{Path: cfg.PolicyPath},
		TTL:    cfg.PolicyTTL,
	})
	if err != nil {
		return fmt.Errorf("build policy cache: %w", err)
	}

	evaluator, err := health.NewEvaluator(policies, check.DefaultRegistry())
	if err != nil {
		return fmt.Errorf("build evaluator: %w", err)
	}

	handler, err := api.NewHandler(evaluator)
	if err != nil {
		return fmt.Errorf("build api: %w", err)
	}

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("watchdog listening", "addr", cfg.ListenAddr, "policy", cfg.PolicyPath, "ttl", cfg.PolicyTTL)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
