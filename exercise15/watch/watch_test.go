// DO NOT EDIT. These tests are the spec. Make them pass by fixing the code
// in watch.go and run.go.
package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

// ---- Step 1 -----------------------------------------------------------------

func TestStep1_Registry(t *testing.T) {
	reg := NewRegistry()
	reg.Register("ok", func(context.Context, string) error { return nil })

	if _, ok := reg.Lookup("ok"); !ok {
		t.Fatal(`Lookup("ok") = false after Register("ok", ...); want true`)
	}
	if _, ok := reg.Lookup("missing"); ok {
		t.Fatal(`Lookup("missing") = true; want false`)
	}
}

// ---- Step 2 -----------------------------------------------------------------

func TestStep2_ParseTargetsRejectsBadJSON(t *testing.T) {
	_, err := ParseTargets([]byte(`[{"name": "oops",`))
	if err == nil {
		t.Fatal("ParseTargets(bad JSON) returned a nil error; want an error")
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("ParseTargets(bad JSON) error = %q; callers must be able to get "+
			"the underlying *json.SyntaxError with errors.As", err)
	}
}

// ---- Step 3 -----------------------------------------------------------------

func TestStep3_Summarize(t *testing.T) {
	results := []Result{
		{Target: "a"},
		{Target: "b", Err: errors.New("boom")},
		{Target: "c"},
	}
	got := Summarize(results)

	if got.Passed != 2 || got.Failed != 1 {
		t.Fatalf("Summarize: Passed=%d Failed=%d; want Passed=2 Failed=1", got.Passed, got.Failed)
	}
	if len(got.Failures) != 1 || got.Failures[0] != "b: boom" {
		t.Fatalf(`Summarize: Failures=%q; want ["b: boom"]`, got.Failures)
	}
}

// ---- Step 4 -----------------------------------------------------------------

func TestStep4_Validate(t *testing.T) {
	good := Target{Name: "home set", Kind: "env", Arg: "HOME"}
	if err := good.Validate(); err != nil {
		t.Fatalf("Validate(%+v) = %v; want nil", good, err)
	}

	bad := Target{Kind: "env", Arg: "HOME"}
	var verr *ValidationError
	if err := bad.Validate(); !errors.As(err, &verr) || verr.Field != "name" {
		t.Fatalf("Validate(%+v) = %v; want a *ValidationError with Field \"name\"", bad, err)
	}
}

func TestStep4_ParseTargetsAcceptsGoodJSON(t *testing.T) {
	data := []byte(`[
		{"name": "go.mod present", "kind": "file", "arg": "go.mod"},
		{"name": "home set",       "kind": "env",  "arg": "HOME"}
	]`)
	targets, err := ParseTargets(data)
	if err != nil {
		t.Fatalf("ParseTargets(good JSON) error = %v; want nil", err)
	}
	if len(targets) != 2 || targets[1].Arg != "HOME" {
		t.Fatalf("ParseTargets(good JSON) = %+v; want the 2 targets", targets)
	}
}

// ---- Step 5 (run with: go test -race ./...) ---------------------------------

func TestStep5_RunAll(t *testing.T) {
	const n = 20
	const delay = 100 * time.Millisecond

	reg := NewRegistry()
	reg.Register("slow", func(context.Context, string) error {
		time.Sleep(delay)
		return nil
	})

	targets := make([]Target, n)
	for i := range targets {
		targets[i] = Target{Name: fmt.Sprintf("t%02d", i), Kind: "slow"}
	}

	start := time.Now()
	results := RunAll(context.Background(), reg, targets)
	elapsed := time.Since(start)

	if len(results) != n {
		t.Fatalf("RunAll returned %d results; want %d (one per target)", len(results), n)
	}
	for i, r := range results {
		if r.Target != targets[i].Name {
			t.Fatalf("results[%d].Target = %q; want %q (results must be in target order)",
				i, r.Target, targets[i].Name)
		}
	}
	// One at a time would take n*delay = 2s. Concurrently it takes ~delay.
	if elapsed > n*delay/2 {
		t.Fatalf("RunAll took %v for %d checks of %v each; the checks must run concurrently",
			elapsed, n, delay)
	}
}
