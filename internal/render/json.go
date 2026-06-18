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
// encoding/json sorts map keys, so two runs differ only in as_of.
func JSON(doc model.Document) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
