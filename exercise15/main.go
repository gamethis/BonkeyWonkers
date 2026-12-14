// Command bonkey-watcher runs the health checks listed in targets.json and
// prints a summary. It exits 1 if any check fails.
//
//	go run .                       # uses ./targets.json
//	go run . -targets other.json
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"bonkey-watcher/watch"
)

func main() {
	path := flag.String("targets", "targets.json", "path to the targets file")
	flag.Parse()

	if err := run(*path); err != nil {
		fmt.Fprintln(os.Stderr, "bonkey-watcher:", err)
		os.Exit(1)
	}
}

func run(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	targets, err := watch.ParseTargets(data)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}

	reg := watch.NewRegistry()
	reg.Register("file", watch.FileExists)
	reg.Register("env", watch.EnvSet)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sum := watch.Summarize(watch.RunAll(ctx, reg, targets))
	for _, f := range sum.Failures {
		fmt.Println("FAIL", f)
	}
	fmt.Printf("%d passed, %d failed\n", sum.Passed, sum.Failed)

	if sum.Failed > 0 {
		return fmt.Errorf("%d check(s) failed", sum.Failed)
	}
	return nil
}
