package render_test

import (
	"strings"
	"testing"

	"github.com/mehrabr/env-outline/internal/render"
)

// TestHumanProjectsSameStruct shows the human view is derived from the document,
// not re-probed: every fact it prints comes from fixedDoc and nothing else.
func TestHumanProjectsSameStruct(t *testing.T) {
	out := render.Human(fixedDoc())

	for _, want := range []string{
		"as_of: 2026-06-25T07:17:01-07:00",
		"platform: macos",
		"privileged: no",
		"python",
		"3.11.9",
		"via python3",
		"(venv: .venv)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("human output missing %q\n---\n%s", want, out)
		}
	}
}

// TestHumanDeterministic guards the projection against map-iteration order and
// other nondeterminism leaking into the rendered text.
func TestHumanDeterministic(t *testing.T) {
	doc := fixedDoc()
	first := render.Human(doc)
	second := render.Human(doc)
	if first != second {
		t.Fatal("human render is not deterministic")
	}
}
