package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
)

const generatedImportPath = "github.com/zapna/core/internal/db/v2029sqlc"

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: verify-v2-029-facade <queries_v2_029.go>")
		os.Exit(2)
	}
	if err := verifyFacade(args[0]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func verifyFacade(path string) error {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.AllErrors)
	if err != nil {
		return fmt.Errorf("parse V2-029 facade: %w", err)
	}
	if file.Name.Name != "db" {
		return fmt.Errorf("V2-029 facade package = %q, want db", file.Name.Name)
	}

	importCount := 0
	aliasCount := 0
	for _, declaration := range file.Decls {
		generated, ok := declaration.(*ast.GenDecl)
		if !ok {
			return fmt.Errorf("V2-029 facade may contain declarations only, found %T", declaration)
		}
		switch generated.Tok {
		case token.IMPORT:
			for _, specification := range generated.Specs {
				importSpec, ok := specification.(*ast.ImportSpec)
				if !ok {
					return fmt.Errorf("V2-029 facade import block contains %T", specification)
				}
				path, err := strconv.Unquote(importSpec.Path.Value)
				if err != nil || path != generatedImportPath || importSpec.Name == nil || importSpec.Name.Name != "v2029sqlc" {
					return fmt.Errorf("V2-029 facade may import only v2029sqlc %q", generatedImportPath)
				}
				importCount++
			}
		case token.TYPE:
			for _, specification := range generated.Specs {
				typeSpec, ok := specification.(*ast.TypeSpec)
				if !ok || !typeSpec.Assign.IsValid() || typeSpec.TypeParams != nil {
					return fmt.Errorf("V2-029 facade may contain only non-generic type aliases")
				}
				selector, ok := typeSpec.Type.(*ast.SelectorExpr)
				if !ok {
					return fmt.Errorf("V2-029 facade alias %q must select a generated v2029sqlc type", typeSpec.Name.Name)
				}
				owner, ok := selector.X.(*ast.Ident)
				if !ok || owner.Name != "v2029sqlc" {
					return fmt.Errorf("V2-029 facade alias %q must be owned by v2029sqlc", typeSpec.Name.Name)
				}
				aliasCount++
			}
		default:
			return fmt.Errorf("V2-029 facade may not declare %s values", generated.Tok)
		}
	}
	if importCount != 1 {
		return fmt.Errorf("V2-029 facade generated import count = %d, want 1", importCount)
	}
	if aliasCount == 0 {
		return fmt.Errorf("V2-029 facade must expose generated type aliases")
	}
	return nil
}
