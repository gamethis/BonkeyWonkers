// Command bonkeydog is the Bonkey Watchdog node agent.
//
// It runs on every edge node. The load balancer polls GET /api/health and
// keeps the node in rotation only while that endpoint returns 200.
//
// main stays thin on purpose: load config, build the app, run until signaled.
// All wiring lives in internal/app.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"bonkey-watchdog/internal/app"
	"bonkey-watchdog/internal/config"
)

func main() {
	cfg, err := config.FromEnv()
	if err != nil {
		slog.Error("invalid configuration", "err", err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg); err != nil {
		slog.Error("watchdog exited", "err", err)
		os.Exit(1)
	}
}
