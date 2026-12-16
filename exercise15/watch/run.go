package watch

import (
	"context"
	"fmt"
	"sync"
)

// Result is the outcome of checking one Target. Err is nil when it passed.
type Result struct {
	Target string
	Err    error
}

// RunAll runs every target's check concurrently and returns one Result per
// target, in the same order as targets.
func RunAll(ctx context.Context, reg *Registry, targets []Target) []Result {
	var results []Result
	var wg sync.WaitGroup

	for _, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results = append(results, runOne(ctx, reg, t))
		}()
	}

	wg.Wait()
	return results
}

func runOne(ctx context.Context, reg *Registry, t Target) Result {
	fn, ok := reg.Lookup(t.Kind)
	if !ok {
		return Result{Target: t.Name, Err: fmt.Errorf("unknown check kind %q", t.Kind)}
	}
	return Result{Target: t.Name, Err: fn(ctx, t.Arg)}
}

// Summary counts passed and failed results.
type Summary struct {
	Passed   int
	Failed   int
	Failures []string // "name: error" for each failed result
}

// Add counts one result.
func (s Summary) Add(r Result) {
	if r.Err == nil {
		s.Passed++
		return
	}
	s.Failed++
	s.Failures = append(s.Failures, fmt.Sprintf("%s: %v", r.Target, r.Err))
}

// Summarize counts all results.
func Summarize(results []Result) Summary {
	var s Summary
	for _, r := range results {
		s.Add(r)
	}
	return s
}
