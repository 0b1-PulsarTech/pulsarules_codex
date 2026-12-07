package typeescapes

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapTypeEscapes

func Collect(fset *token.FileSet, file *ast.File) []syntax.TypeEscape {
	var found []syntax.TypeEscape
	constraints := map[*ast.FieldList]bool{}
	dictated := dictatedFields(file)
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncType:
			constraints[typed.TypeParams] = true
		case *ast.TypeSpec:
			constraints[typed.TypeParams] = true
		case *ast.FieldList:
			return !constraints[typed]
		case *ast.Field:
			if !dictated[typed] {
				found = append(found, inType(fset, typed.Type)...)
			}
			return false
		}
		return true
	})
	return found
}

func inType(fset *token.FileSet, expr ast.Expr) []syntax.TypeEscape {
	var found []syntax.TypeEscape
	ast.Inspect(expr, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.IndexExpr:
			found = append(found, inType(fset, typed.X)...)
			return false
		case *ast.IndexListExpr:
			found = append(found, inType(fset, typed.X)...)
			return false
		}
		if text, ok := spelling(node); ok {
			found = append(found, syntax.TypeEscape{
				Line: fset.Position(node.Pos()).Line, Kind: syntax.EscapeUntyped, Text: text,
			})
		}
		return true
	})
	return found
}

func spelling(node ast.Node) (string, bool) {
	switch typed := node.(type) {
	case *ast.Ident:
		return typed.Name, typed.Name == "any"
	case *ast.InterfaceType:
		return "interface{}", typed.Methods == nil || len(typed.Methods.List) == 0
	}
	return "", false
}
