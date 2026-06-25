package render_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mehrabr/env-outline/internal/model"
	"github.com/mehrabr/env-outline/internal/probe"
	"github.com/mehrabr/env-outline/internal/render"
)

// goldenPath resolves a fixture under schema/golden.
func goldenPath(name string) string {
	return filepath.Join("..", "..", "schema", "golden", name)
}

// checkGolden compares rendered output to a stored fixture, or rewrites the
// fixture when ENVOUTLINE_UPDATE_GOLDEN is set.
func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := goldenPath(name)
	if os.Getenv("ENVOUTLINE_UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("golden %s mismatch.\n got:\n%s\nwant:\n%s", name, got, want)
	}
}

// fixedDoc is the canned document the golden tests assert against. as_of is
// pinned so the only moving part of a real run is held constant here.
func fixedDoc() model.Document {
	return model.Document{
		SchemaVersion: model.SchemaVersion,
		AsOf:          "2026-06-25T07:17:01-07:00",
		Platform:      "macos",
		Privileged:    false,
		Runtimes:      []model.Runtime{probe.Fake()},
		Ports:         []model.Port{},
	}
}

func TestGoldenS0(t *testing.T) {
	got, err := render.JSON(fixedDoc())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	checkGolden(t, "s0_fake.json", got)
}

// TestGoldenFull pins the canonical JSON for a fully populated snapshot: every
// default axis present. It is the schema-conformance spine for the complete
// document -- the agent cannot drift the contract without this failing.
func TestGoldenFull(t *testing.T) {
	got, err := render.JSON(fullDefaultDoc())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	checkGolden(t, "full.json", got)
}

// TestDeterminism is the build's spine: two renders of an unchanged document
// must be byte-identical. as_of is the only field allowed to vary, and it is
// fixed here, so any difference at all is a failure.
func TestDeterminism(t *testing.T) {
	doc := fixedDoc()
	a, err := render.JSON(doc)
	if err != nil {
		t.Fatal(err)
	}
	b, err := render.JSON(doc)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("non-deterministic render:\n%s\n---\n%s", a, b)
	}
}
