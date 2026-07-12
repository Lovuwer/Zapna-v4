package main

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	canonicalImport      = "github.com/zapna/core/internal/observability"
	productionGOOS       = "linux"
	productionGOARCH     = "amd64"
	productionGoMinor    = 26
	productionCompiler   = "gc"
	productionCgoEnabled = true
)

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
	buildContext := productionBuildContext()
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
		matches, err := buildContext.MatchFile(filepath.Dir(path), filepath.Base(path))
		if err != nil {
			return err
		}
		if !matches {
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

func productionBuildContext() build.Context {
	context := build.Default
	context.GOOS = productionGOOS
	context.GOARCH = productionGOARCH
	context.Compiler = productionCompiler
	context.CgoEnabled = productionCgoEnabled
	context.BuildTags = []string{}
	context.ToolTags = []string{}
	context.ReleaseTags = make([]string, 0, productionGoMinor)
	for minor := 1; minor <= productionGoMinor; minor++ {
		context.ReleaseTags = append(context.ReleaseTags, "go1."+strconv.Itoa(minor))
	}
	return context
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
		entries, resolved := resolveLabelMap(file, call, call.Args[1], canonicalAliases)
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

func resolveLabelMap(file *ast.File, call *ast.CallExpr, expression ast.Expr, canonicalAliases map[string]bool) ([]LabelEntry, bool) {
	if literal, ok := expression.(*ast.CompositeLit); ok {
		return mapEntries(literal)
	}
	identifier, ok := expression.(*ast.Ident)
	if !ok || identifier.Obj == nil {
		return nil, false
	}
	literal := declaredMapLiteral(identifier.Obj)
	if literal == nil {
		return nil, false
	}
	callBody := enclosingFunctionBody(file, call.Pos())
	declarationBody := enclosingFunctionBody(file, literal.Pos())
	if callBody == nil || declarationBody != callBody || mapUnsafeBeforeCall(file, call, identifier.Obj, literal.Pos(), canonicalAliases) {
		return nil, false
	}
	return mapEntries(literal)
}

func enclosingFunctionBody(file *ast.File, position token.Pos) *ast.BlockStmt {
	if position == token.NoPos {
		return nil
	}
	var enclosing *ast.BlockStmt
	ast.Inspect(file, func(node ast.Node) bool {
		var body *ast.BlockStmt
		switch function := node.(type) {
		case *ast.FuncDecl:
			body = function.Body
		case *ast.FuncLit:
			body = function.Body
		default:
			return true
		}
		if body == nil || position < body.Pos() || position > body.End() {
			return false
		}
		enclosing = body
		return true
	})
	return enclosing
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

func mapUnsafeBeforeCall(file *ast.File, call *ast.CallExpr, object *ast.Object, declaration token.Pos, canonicalAliases map[string]bool) bool {
	unsafe := false
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil || unsafe || node.Pos() <= declaration || node.Pos() >= call.Pos() {
			return !unsafe
		}
		switch current := node.(type) {
		case *ast.AssignStmt:
			for _, left := range current.Lhs {
				if referencesObject(left, object) {
					unsafe = true
					return false
				}
			}
			for _, right := range current.Rhs {
				if mapValueEscapes(right, object, call, canonicalAliases) {
					unsafe = true
					return false
				}
			}
		case *ast.ValueSpec:
			for _, value := range current.Values {
				if mapValueEscapes(value, object, call, canonicalAliases) {
					unsafe = true
					return false
				}
			}
		case *ast.SendStmt:
			if mapValueEscapes(current.Value, object, call, canonicalAliases) {
				unsafe = true
				return false
			}
		case *ast.ReturnStmt:
			for _, result := range current.Results {
				if mapValueEscapes(result, object, call, canonicalAliases) {
					unsafe = true
					return false
				}
			}
		case *ast.CallExpr:
			if isProvenReadOnlyCall(current, canonicalAliases) {
				break
			}
			if mapValueEscapes(current, object, call, canonicalAliases) {
				unsafe = true
				return false
			}
		}
		return true
	})
	return unsafe
}

func isReadOnlyBuiltinCall(call *ast.CallExpr) bool {
	identifier, ok := call.Fun.(*ast.Ident)
	return ok && identifier.Name == "len" && identifier.Obj == nil
}

func isProvenReadOnlyCall(call *ast.CallExpr, canonicalAliases map[string]bool) bool {
	if isReadOnlyBuiltinCall(call) {
		return true
	}
	recorder, qualifier, canonical := recorderBinding(call.Fun, canonicalAliases)
	return recorder != "" && qualifier != "" && canonical
}

func mapValueEscapes(expression ast.Expr, object *ast.Object, targetCall *ast.CallExpr, canonicalAliases map[string]bool) bool {
	found := false
	ast.Inspect(expression, func(node ast.Node) bool {
		if node == nil || found {
			return false
		}
		if call, ok := node.(*ast.CallExpr); ok && (call == targetCall || isProvenReadOnlyCall(call, canonicalAliases)) {
			return false
		}
		if identifier, ok := node.(*ast.Ident); ok && identifier.Obj == object {
			found = true
			return false
		}
		return true
	})
	return found
}

func referencesObject(expression ast.Expr, object *ast.Object) bool {
	found := false
	ast.Inspect(expression, func(node ast.Node) bool {
		if node == nil || found {
			return false
		}
		if identifier, ok := node.(*ast.Ident); ok && identifier.Obj == object {
			found = true
			return false
		}
		return true
	})
	return found
}
