// Command env-outline emits a compact, fact-only snapshot of the local machine
// for a coding agent. Arg parsing lives here; everything else delegates.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/mehrabr/env-outline/internal/model"
	"github.com/mehrabr/env-outline/internal/probe"
	"github.com/mehrabr/env-outline/internal/render"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	jsonOut := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonOut = true
		default:
			fmt.Fprintf(stderr, "env-outline: unknown flag %q\n", a)
			return 2
		}
	}

	doc := model.Document{
		SchemaVersion: model.SchemaVersion,
		AsOf:          time.Now().Format(time.RFC3339),
		Platform:      probe.Platform(),
		Privileged:    os.Geteuid() == 0,
		Runtimes:      []model.Runtime{probe.Fake()},
		Ports:         []model.Port{},
	}

	out, err := render.JSON(doc)
	if err != nil {
		fmt.Fprintf(stderr, "env-outline: render failed: %v\n", err)
		return 3
	}
	_ = jsonOut // human projection lands in S1; S0 emits JSON only
	stdout.Write(out)
	return 0
}
