// Command env-outline emits a compact, fact-only snapshot of the local machine
// for a coding agent. Arg parsing lives here; the work delegates to the engine,
// probes, and renderer.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mehrabr/env-outline/internal/engine"
	"github.com/mehrabr/env-outline/internal/env"
	"github.com/mehrabr/env-outline/internal/model"
	"github.com/mehrabr/env-outline/internal/probe"
	"github.com/mehrabr/env-outline/internal/render"
)

type config struct {
	json     bool
	timeout  time.Duration
	axes     map[string]bool // empty means all
	manifest string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	cfg, code, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "env-outline: %v\n", err)
		return code
	}

	doc := collect(cfg)

	var out []byte
	if cfg.json {
		b, rerr := render.JSON(doc)
		if rerr != nil {
			fmt.Fprintf(stderr, "env-outline: render failed: %v\n", rerr)
			return 3
		}
		out = b
	} else {
		out = []byte(render.Human(doc))
	}
	stdout.Write(out)
	return 0
}

// collect assembles the snapshot. Until later stories add real axes it runs the
// one fake runtime probe through the engine so the timeout path is exercised.
func collect(cfg config) model.Document {
	privileged := os.Geteuid() == 0
	doc := model.Document{
		SchemaVersion: model.SchemaVersion,
		AsOf:          time.Now().Format(time.RFC3339),
		Platform:      probe.Platform(),
		Privileged:    privileged,
		Runtimes:      []model.Runtime{},
		Ports:         []model.Port{},
	}

	if cfg.wants("runtimes") {
		doc.Runtimes = engine.RunAll(cfg.timeout, probe.RuntimeTasks())
	}

	if cfg.wants("ports") {
		doc.Ports = probe.Ports(cfg.timeout)
		if !privileged && anyDenied(doc.Ports) {
			doc.Caveats = append(doc.Caveats, "running unprivileged; some port owners hidden")
		}
	}

	if cfg.wants("env") {
		environ := os.Environ()
		e := env.Resolve(environ)
		cwd, _ := os.Getwd()
		e.Manifest = env.ManifestDiff(environ, cwd, cfg.manifest)
		doc.Env = &e
	}

	if cfg.wants("tools") {
		t := probe.Tools(cfg.timeout)
		doc.Tools = &t
	}

	return doc
}

func anyDenied(ports []model.Port) bool {
	for _, p := range ports {
		if p.Status == model.StatusDenied {
			return true
		}
	}
	return false
}

func (c config) wants(axis string) bool {
	if len(c.axes) == 0 {
		return true
	}
	return c.axes[axis]
}

func parseArgs(args []string) (config, int, error) {
	cfg := config{timeout: 500 * time.Millisecond}
	for i := 0; i < len(args); i++ {
		name, inline, hasInline := splitFlag(args[i])
		next := func() (string, bool) {
			if hasInline {
				return inline, true
			}
			if i+1 < len(args) {
				i++
				return args[i], true
			}
			return "", false
		}
		switch name {
		case "--json":
			cfg.json = true
		case "--timeout":
			v, ok := next()
			if !ok {
				return cfg, 2, fmt.Errorf("--timeout needs a value in milliseconds")
			}
			ms, err := strconv.Atoi(v)
			if err != nil || ms < 0 {
				return cfg, 2, fmt.Errorf("--timeout: invalid milliseconds %q", v)
			}
			cfg.timeout = time.Duration(ms) * time.Millisecond
		case "--axes":
			v, ok := next()
			if !ok {
				return cfg, 2, fmt.Errorf("--axes needs a comma-separated list")
			}
			cfg.axes = parseAxes(v)
		case "--manifest":
			v, ok := next()
			if !ok {
				return cfg, 2, fmt.Errorf("--manifest needs a file path")
			}
			cfg.manifest = v
		default:
			return cfg, 2, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	return cfg, 0, nil
}

func splitFlag(arg string) (name, value string, hasValue bool) {
	return strings.Cut(arg, "=")
}

func parseAxes(v string) map[string]bool {
	out := map[string]bool{}
	for _, a := range strings.Split(v, ",") {
		a = strings.TrimSpace(a)
		if a != "" {
			out[a] = true
		}
	}
	return out
}
