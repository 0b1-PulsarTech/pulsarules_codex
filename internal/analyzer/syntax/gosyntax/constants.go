package gosyntax

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
)

func constants(file *ast.File) []syntax.Constant {
	var found []syntax.Constant
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			if value, isValue := spec.(*ast.ValueSpec); isValue {
				found = append(found, specConstants(value)...)
			}
		}
	}
	return found
}

func specConstants(spec *ast.ValueSpec) []syntax.Constant {
	var found []syntax.Constant
	for idx, name := range spec.Names {
		if idx >= len(spec.Values) {
			continue
		}
		item := syntax.Constant{
			Name:     name.Name,
			Value:    types.ExprString(spec.Values[idx]),
			Exported: ast.IsExported(name.Name),
		}
		if alias, isAlias := ast.Unparen(spec.Values[idx]).(*ast.Ident); isAlias {
			item.Alias = alias.Name
			found = append(found, item)
			continue
		}
		measure := duration.Go(spec.Values[idx])
		if !measure.HasMillis {
			continue
		}
		item.Millis, item.HasMillis = measure.Millis, true
		found = append(found, item)
	}
	return found
}
