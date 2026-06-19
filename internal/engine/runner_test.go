package engine_test

import (
	"context"
	"testing"
	"time"

	"github.com/mehrabr/env-outline/internal/engine"
	"github.com/mehrabr/env-outline/internal/model"
)

// TestEveryTaskHangs is the reliability spine: if every probe overruns, the
// command must still return a full set of results within timeout + a small
// constant, each one the timeout placeholder. This is the property that makes
// the tool more reliable than the calls it replaces.
func TestEveryTaskHangs(t *testing.T) {
	timeout := 50 * time.Millisecond
	tasks := make([]engine.Task[model.Runtime], 8)
	for i := range tasks {
		tasks[i] = engine.Task[model.Runtime]{
			Run: func(ctx context.Context) model.Runtime {
				time.Sleep(time.Hour) // never finishes within the budget
				return model.Runtime{Status: model.StatusOK}
			},
			OnTimeout: func() model.Runtime {
				return model.Runtime{Name: "x", Status: model.StatusTimeout}
			},
		}
	}

	start := time.Now()
	got := engine.RunAll(timeout, tasks)
	elapsed := time.Since(start)

	if elapsed > timeout+500*time.Millisecond {
		t.Fatalf("RunAll blocked: took %v for a %v budget", elapsed, timeout)
	}
	if len(got) != len(tasks) {
		t.Fatalf("got %d results, want %d", len(got), len(tasks))
	}
	for i, r := range got {
		if r.Status != model.StatusTimeout {
			t.Errorf("result %d: status %q, want timeout", i, r.Status)
		}
	}
}

// TestFastTasksPassThrough confirms the happy path returns real values in input
// order and does not wait out the timeout.
func TestFastTasksPassThrough(t *testing.T) {
	tasks := []engine.Task[int]{
		{Run: func(context.Context) int { return 1 }, OnTimeout: func() int { return -1 }},
		{Run: func(context.Context) int { return 2 }, OnTimeout: func() int { return -1 }},
		{Run: func(context.Context) int { return 3 }, OnTimeout: func() int { return -1 }},
	}
	start := time.Now()
	got := engine.RunAll(500*time.Millisecond, tasks)
	if time.Since(start) > 100*time.Millisecond {
		t.Fatalf("fast tasks waited on the timeout")
	}
	for i, want := range []int{1, 2, 3} {
		if got[i] != want {
			t.Errorf("result %d = %d, want %d", i, got[i], want)
		}
	}
}

// TestMixed proves a single slow task does not drag down the fast ones and only
// the slow one is reported as timed out.
func TestMixed(t *testing.T) {
	timeout := 50 * time.Millisecond
	tasks := []engine.Task[string]{
		{Run: func(context.Context) string { return "fast" }, OnTimeout: func() string { return "TO" }},
		{Run: func(ctx context.Context) string { time.Sleep(time.Hour); return "slow" }, OnTimeout: func() string { return "TO" }},
		{Run: func(context.Context) string { return "fast2" }, OnTimeout: func() string { return "TO" }},
	}
	got := engine.RunAll(timeout, tasks)
	want := []string{"fast", "TO", "fast2"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("result %d = %q, want %q", i, got[i], want[i])
		}
	}
}
