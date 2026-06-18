package render_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mehrabr/env-outline/internal/model"
	"github.com/mehrabr/env-outline/internal/probe"
	"github.com/mehrabr/env-outline/internal/render"
)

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
	want, err := os.ReadFile(filepath.Join("..", "..", "schema", "golden", "s0_fake.json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	got, err := render.JSON(fixedDoc())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("golden mismatch.\n got:\n%s\nwant:\n%s", got, want)
	}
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
