package orderlifecycle_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"strconv"
	"strings"
	"testing"
)

func TestOrderLifecycleHasNoRuntimeAuthorityImports(t *testing.T) {
	t.Parallel()

	allowed := map[string]bool{
		"errors":  true,
		"fmt":     true,
		"sort":    true,
		"strings": true,
		"time":    true,
	}
	packages, err := parser.ParseDir(token.NewFileSet(), ".", func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range packages {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if !allowed[path] {
					t.Errorf("non-stdlib or unreviewed production import %q", path)
				}
			}
		}
	}
}
