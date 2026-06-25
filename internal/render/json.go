// Package render turns a model.Document into output. JSON is canonical; the
// human view (human.go) is a pure projection of the same struct.
package render

import (
	"bytes"
	"encoding/json"

	"github.com/mehrabr/env-outline/internal/model"
)

// JSON renders the document as canonical, deterministic JSON: two-space indent,
// no HTML escaping, trailing newline. Struct field order fixes key order and
// encoding/json sorts map keys, so two runs differ only in as_of. This is the
// emitted, human-diffable surface.
func JSON(doc model.Document) ([]byte, error) {
	return encode(doc, true)
}

// CompactJSON renders the same canonical document with no indentation. It is the
// agent-facing token surface the budget gate measures: indentation is display,
// not reasoning load, so the budget bounds semantic content, not whitespace.
func CompactJSON(doc model.Document) ([]byte, error) {
	return encode(doc, false)
}

// encode is the single serializer both surfaces share; indent is the only knob,
// which keeps the renderer the one place output is shaped.
func encode(doc model.Document, indent bool) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if indent {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
