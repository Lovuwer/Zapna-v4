package main

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const canonicalImport = "github.com/zapna/core/internal/observability"

type LabelEntry struct {
	Label   string `json:"label"`
	Literal bool   `json:"literal"`
	Value   string `json:"value,omitempty"`
}

type Recording struct {
	Recorder  string       `json:"recorder"`
	Metric    string       `json:"metric"`
	Canonical bool         `json:"canonical"`
	Resolved  bool         `json:"resolved"`
	Entries   []LabelEntry `json:"entries,omitempty"`
	File      string       `json:"file,omitempty"`
	Line      int          `json:"line,omitempty"`
}

func main() {
	root := flag.String("root", ".", "repository root to analyze")
	flag.Parse()
	recordings, err := analyzeRoot(*root)
	if err != nil {
		panic(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(recordings); err != nil {
		panic(err)
	}
}

func analyzeRoot(root string) ([]Recording, error) {
	base := filepath.Join(root, "services", "core")
	var recordings []Recording
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		normalized := filepath.ToSlash(path)
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(normalized, "/internal/observability/") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fileRecordings, err := analyzeSource(path, source)
		if err != nil {
			return err
		}
		recordings = append(recordings, fileRecordings...)
		return nil
	})
	if os.IsNotExist(err) {
		return []Recording{}, nil
	}
	return recordings, err
}

func analyzeSource(filename string, source []byte) ([]Recording, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, source, parser.AllErrors)
	if err != nil {
		return nil, err
	}
	canonicalAliases := map[string]bool{}
	for _, imported := range file.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil || path != canonicalImport {
			continue
		}
		alias := filepath.Base(path)
		if imported.Name != nil {
			alias = imported.Name.Name
		}
		if alias != "." && alias != "_" {
			canonicalAliases[alias] = true
		}
	}
	var recordings []Recording
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		recorder, qualifier, canonical := recorderBinding(call.Fun, canonicalAliases)
		if recorder == "" || len(call.Args) < 2 {
			return true
		}
		metric, ok := stringLiteral(call.Args[0])
		if !ok || !strings.HasPrefix(metric, "upload_") {
			return true
		}
		entries, resolved := resolveLabelMap(file, call, call.Args[1])
		position := fset.Position(call.Pos())
		recordings = append(recordings, Recording{
			Recorder: recorder, Metric: metric, Canonical: canonical && qualifier != "",
			Resolved: resolved, Entries: entries, File: filename, Line: position.Line,
		})
		return true
	})
	return recordings, nil
}

func recorderBinding(expression ast.Expr, canonicalAliases map[string]bool) (string, string, bool) {
	switch function := expression.(type) {
	case *ast.SelectorExpr:
		if function.Sel.Name != "RecordUploadMetric" && function.Sel.Name != "RecordUploadGauge" {
			return "", "", false
		}
		qualifier, ok := function.X.(*ast.Ident)
		if !ok {
			return function.Sel.Name, "", false
		}
		return function.Sel.Name, qualifier.Name, canonicalAliases[qualifier.Name] && qualifier.Obj == nil
	case *ast.Ident:
		if function.Name == "RecordUploadMetric" || function.Name == "RecordUploadGauge" {
			return function.Name, "", false
		}
	}
	return "", "", false
}

func resolveLabelMap(file *ast.File, call *ast.CallExpr, expression ast.Expr) ([]LabelEntry, bool) {
	if literal, ok := expression.(*ast.CompositeLit); ok {
		return mapEntries(literal)
	}
	identifier, ok := expression.(*ast.Ident)
	if !ok || identifier.Obj == nil {
		return nil, false
	}
	literal := declaredMapLiteral(identifier.Obj)
	if literal == nil || mapMutatedBeforeCall(file, call, identifier.Obj, literal.Pos()) {
		return nil, false
	}
	return mapEntries(literal)
}

func declaredMapLiteral(object *ast.Object) *ast.CompositeLit {
	switch declaration := object.Decl.(type) {
	case *ast.AssignStmt:
		for index, left := range declaration.Lhs {
			identifier, ok := left.(*ast.Ident)
			if ok && identifier.Obj == object && index < len(declaration.Rhs) {
				literal, _ := declaration.Rhs[index].(*ast.CompositeLit)
				return literal
			}
		}
	case *ast.ValueSpec:
		for index, name := range declaration.Names {
			if name.Obj == object && index < len(declaration.Values) {
				literal, _ := declaration.Values[index].(*ast.CompositeLit)
				return literal
			}
		}
	}
	return nil
}

func mapEntries(literal *ast.CompositeLit) ([]LabelEntry, bool) {
	entries := make([]LabelEntry, 0, len(literal.Elts))
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil, false
		}
		label, ok := stringLiteral(pair.Key)
		if !ok {
			return nil, false
		}
		value, literalValue := stringLiteral(pair.Value)
		entries = append(entries, LabelEntry{Label: label, Literal: literalValue, Value: value})
	}
	return entries, true
}

func stringLiteral(expression ast.Expr) (string, bool) {
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(literal.Value)
	return value, err == nil
}

func mapMutatedBeforeCall(file *ast.File, call *ast.CallExpr, object *ast.Object, declaration token.Pos) bool {
	mutated := false
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil || mutated || node.Pos() <= declaration || node.Pos() >= call.Pos() {
			return !mutated
		}
		switch current := node.(type) {
		case *ast.AssignStmt:
			for _, left := range current.Lhs {
				if referencesObject(left, object) {
					mutated = true
					return false
				}
			}
			for _, right := range current.Rhs {
				if identifier, ok := right.(*ast.Ident); ok && identifier.Obj == object {
					mutated = true
					return false
				}
			}
		case *ast.CallExpr:
			name := ""
			if identifier, ok := current.Fun.(*ast.Ident); ok {
				name = identifier.Name
			}
			if name == "delete" || name == "clear" {
				for _, argument := range current.Args {
					if referencesObject(argument, object) {
						mutated = true
						return false
					}
				}
			}
		case *ast.UnaryExpr:
			if current.Op == token.AND && referencesObject(current.X, object) {
				mutated = true
				return false
			}
		}
		return true
	})
	return mutated
}

func referencesObject(expression ast.Expr, object *ast.Object) bool {
	switch value := expression.(type) {
	case *ast.Ident:
		return value.Obj == object
	case *ast.IndexExpr:
		return referencesObject(value.X, object)
	}
	return false
}
