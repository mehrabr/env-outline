package probe

import (
	"context"
	"os/exec"
	"time"

	"github.com/mehrabr/env-outline/internal/engine"
	"github.com/mehrabr/env-outline/internal/model"
)

// toolSpec is a present/missing probe. Candidates carry the renames worth
// reporting (podman answering for docker); the first one on PATH wins and is
// recorded as probed_via.
type toolSpec struct {
	name       string
	candidates []string
}

// lookFunc resolves a command on PATH. Injectable so present/missing splits can
// be tested without depending on what the test machine has installed.
type lookFunc func(string) (string, error)

// toolResult is the per-tool outcome the engine collects before it is folded
// into model.Tools.
type toolResult struct {
	name      string
	probedVia string
	present   bool
}

func (s toolSpec) run(look lookFunc) toolResult {
	for _, cand := range s.candidates {
		if _, err := look(cand); err == nil {
			return toolResult{name: s.name, probedVia: cand, present: true}
		}
	}
	return toolResult{name: s.name}
}

// toolCatalog is the curated default set: version control, build, transfer,
// json, search, containers, and the language package managers. Order here is
// the output order.
func toolCatalog() []toolSpec {
	return []toolSpec{
		{name: "git", candidates: []string{"git"}},
		{name: "make", candidates: []string{"make"}},
		{name: "curl", candidates: []string{"curl"}},
		{name: "jq", candidates: []string{"jq"}},
		{name: "rg", candidates: []string{"rg"}},
		{name: "docker", candidates: []string{"docker", "podman"}},
		{name: "npm", candidates: []string{"npm"}},
		{name: "pip", candidates: []string{"pip3", "pip"}},
		{name: "cargo", candidates: []string{"cargo"}},
		{name: "gh", candidates: []string{"gh"}},
		{name: "terraform", candidates: []string{"terraform"}},
	}
}

// Tools probes the curated set in parallel under the timeout and folds the
// results into the present/missing split, preserving catalog order.
func Tools(timeout time.Duration) model.Tools {
	specs := toolCatalog()
	tasks := make([]engine.Task[toolResult], len(specs))
	for i := range specs {
		s := specs[i]
		tasks[i] = engine.Task[toolResult]{
			Run:       func(ctx context.Context) toolResult { return s.run(exec.LookPath) },
			OnTimeout: func() toolResult { return toolResult{name: s.name} },
		}
	}
	return assembleTools(engine.RunAll(timeout, tasks))
}

func assembleTools(results []toolResult) model.Tools {
	out := model.Tools{Present: []model.Tool{}, Missing: []string{}}
	for _, r := range results {
		if r.present {
			out.Present = append(out.Present, model.Tool{Name: r.name, ProbedVia: r.probedVia})
		} else {
			out.Missing = append(out.Missing, r.name)
		}
	}
	return out
}
