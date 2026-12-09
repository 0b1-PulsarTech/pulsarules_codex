package names

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

func constraintFacts(iface *ast.InterfaceType) (direct bool, embeds string) {
	var idents []string
	for _, field := range iface.Methods.List {
		if len(field.Names) != 0 {
			continue
		}
		if isTypeElement(field.Type) {
			direct = true
			continue
		}
		if ident, isIdent := field.Type.(*ast.Ident); isIdent {
			idents = append(idents, ident.Name)
		}
	}
	return direct, strings.Join(idents, ",")
}

func isTypeElement(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return isBuiltinElement(typed.Name)
	case *ast.SelectorExpr:
		return slices.Contains(strings.Fields("Ordered Integer Signed Unsigned Float Complex"),
			typed.Sel.Name)
	}
	return isTypeLiteral(expr)
}

func isBuiltinElement(name string) bool {
	if name == "comparable" {
		return true
	}
	builtin, isType := types.Universe.Lookup(name).(*types.TypeName)
	return isType && !types.IsInterface(builtin.Type())
}

func isTypeLiteral(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr, *ast.ArrayType, *ast.MapType, *ast.ChanType,
		*ast.FuncType, *ast.StructType:
		return true
	}
	return false
}
