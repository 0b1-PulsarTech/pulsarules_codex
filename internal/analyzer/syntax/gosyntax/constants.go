package gosyntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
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
		if idx >= len(spec.Values) || !isDurationExpr(spec.Values[idx]) {
			continue
		}
		found = append(found, syntax.Constant{
			Name:     name.Name,
			Value:    types.ExprString(spec.Values[idx]),
			Exported: unicode.IsUpper([]rune(name.Name)[0]),
		})
	}
	return found
}

func isDurationExpr(expr ast.Expr) bool {
	if _, isAlias := ast.Unparen(expr).(*ast.Ident); isAlias {
		return true
	}
	units, ok := durationUnits(expr)
	return ok && units == 1
}

func durationUnits(expr ast.Expr) (units int, ok bool) {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return 0, typed.Kind == token.INT || typed.Kind == token.FLOAT
	case *ast.SelectorExpr:
		pkg, isIdent := typed.X.(*ast.Ident)
		return 1, isIdent && pkg.Name == "time"
	case *ast.BinaryExpr:
		left, leftOK := durationUnits(typed.X)
		right, rightOK := durationUnits(typed.Y)
		return left + right, typed.Op == token.MUL && leftOK && rightOK && left+right == 1
	}
	return 0, false
}
