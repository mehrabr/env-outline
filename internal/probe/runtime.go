package probe

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/mehrabr/env-outline/internal/engine"
	"github.com/mehrabr/env-outline/internal/model"
)

// runtimeSpec is a declarative probe: try each candidate command in order, take
// the first whose output parses to a version, and record the winning command as
// probed_via. Adding a runtime is adding a spec, never touching the engine.
type runtimeSpec struct {
	name       string
	candidates []string // commands to try, in priority order
	args       []string // version-printing arguments
	parse      func(string) (string, bool)
	extra      func() map[string]string // optional per-runtime detail
}

// execFunc runs a command and returns its combined output. It is injectable so
// candidate-fallback and probed_via can be tested without real binaries.
type execFunc func(ctx context.Context, name string, args ...string) (string, error)

// realExec runs the command under the probe's context budget, merging stdout and
// stderr because runtimes disagree on where they print their version (java uses
// stderr, most use stdout).
func realExec(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

func (s runtimeSpec) run(ctx context.Context, run execFunc) model.Runtime {
	for _, cand := range s.candidates {
		out, err := run(ctx, cand, s.args...)
		if err != nil {
			continue // candidate absent or failed; try the next name
		}
		ver, ok := s.parse(out)
		if !ok {
			continue
		}
		r := model.Runtime{Name: s.name, Version: ver, Status: model.StatusOK, ProbedVia: cand}
		if s.extra != nil {
			if e := s.extra(); len(e) > 0 {
				r.Extra = e
			}
		}
		return r
	}
	return model.Runtime{Name: s.name, Status: model.StatusMissing}
}

// semverRe matches the first dotted version in a tool's output. One pattern
// covers "Python 3.11.9", "v20.14.0", "go1.22.1", "rustc 1.77.0 (...)", and a
// quoted java version, which is why the tool does not special-case python.
var semverRe = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?`)

func parseSemver(out string) (string, bool) {
	m := semverRe.FindString(out)
	if m == "" {
		return "", false
	}
	return m, true
}

// pythonExtra reports the active virtualenv by directory name when one is set.
func pythonExtra() map[string]string {
	if v := os.Getenv("VIRTUAL_ENV"); v != "" {
		return map[string]string{"venv": filepath.Base(v)}
	}
	return nil
}

// runtimeCatalog is the v0 runtime set. Order here is the output order. The
// candidate lists carry the renames agents will not guess: node->nodejs on
// Debian, python->python3 nearly everywhere.
func runtimeCatalog() []runtimeSpec {
	return []runtimeSpec{
		{name: "python", candidates: []string{"python3", "python"}, args: []string{"--version"}, parse: parseSemver, extra: pythonExtra},
		{name: "node", candidates: []string{"node", "nodejs"}, args: []string{"--version"}, parse: parseSemver},
		{name: "go", candidates: []string{"go"}, args: []string{"version"}, parse: parseSemver},
		{name: "rustc", candidates: []string{"rustc"}, args: []string{"--version"}, parse: parseSemver},
		{name: "ruby", candidates: []string{"ruby"}, args: []string{"--version"}, parse: parseSemver},
		{name: "java", candidates: []string{"java"}, args: []string{"-version"}, parse: parseSemver},
	}
}

// RuntimeTasks builds one engine task per runtime spec. Each runs its candidate
// fallback under the engine's timeout and reports "timeout" if it overruns.
func RuntimeTasks() []engine.Task[model.Runtime] {
	specs := runtimeCatalog()
	tasks := make([]engine.Task[model.Runtime], len(specs))
	for i := range specs {
		s := specs[i]
		tasks[i] = engine.Task[model.Runtime]{
			Run:       func(ctx context.Context) model.Runtime { return s.run(ctx, realExec) },
			OnTimeout: func() model.Runtime { return model.Runtime{Name: s.name, Status: model.StatusTimeout} },
		}
	}
	return tasks
}
