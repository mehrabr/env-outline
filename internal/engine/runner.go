// Package engine is the sealed core: it runs probe work in parallel under a
// per-task timeout and never blocks past that budget, even if every task hangs.
// It is generic and axis-agnostic — it knows nothing about runtimes, ports, or
// secrets. Sealed after S1; later stories add probe definitions, not engine
// behavior.
package engine

import (
	"context"
	"sync"
	"time"
)

// Task is one unit of probe work. Run does the work under the supplied context;
// OnTimeout produces the typed placeholder (a struct carrying status "timeout")
// to return when Run exceeds the budget. Keeping OnTimeout with the task is what
// lets the generic runner stay ignorant of every axis's result type.
type Task[T any] struct {
	Run       func(ctx context.Context) T
	OnTimeout func() T
}

// RunAll executes every task in parallel, each bounded by timeout, and returns
// results in input order. A task that overruns yields its OnTimeout value; a
// hung task cannot delay the others or the whole call beyond timeout + ε.
func RunAll[T any](timeout time.Duration, tasks []Task[T]) []T {
	results := make([]T, len(tasks))
	var wg sync.WaitGroup
	for i := range tasks {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = runOne(timeout, tasks[i])
		}(i)
	}
	wg.Wait()
	return results
}

// runOne bounds a single task. The done channel is buffered so a late-finishing
// Run goroutine never blocks on send after we have already taken the timeout
// path; it exits on its own. For a short-lived CLI that leak is harmless.
func runOne[T any](timeout time.Duration, task Task[T]) T {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan T, 1)
	go func() { done <- task.Run(ctx) }()

	select {
	case r := <-done:
		return r
	case <-ctx.Done():
		return task.OnTimeout()
	}
}
