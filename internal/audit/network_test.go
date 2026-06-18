// Package audit holds build-level invariants that are tests, not runtime code.
package audit

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// forbidden lists packages that can open a socket. The CLI reads the local
// machine and makes zero network calls (spec restriction 4, also a security
// property); importing any of these is the breach this test catches.
var forbidden = map[string]bool{
	"net":      true,
	"net/http": true,
	"net/rpc":  true,
	"net/smtp": true,
}

// TestNoNetworkImports fails if any non-test source file imports a networking
// package. Source-level enforcement is the portable proxy for "opens no socket".
func TestNoNetworkImports(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		for _, imp := range f.Imports {
			pkg := strings.Trim(imp.Path.Value, `"`)
			if forbidden[pkg] {
				t.Errorf("%s imports forbidden network package %q", path, pkg)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}
