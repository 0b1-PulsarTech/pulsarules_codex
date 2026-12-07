package ctxroots

import (
	"go/ast"
	"strings"
)

func isBlank(field *ast.Field) bool {
	return len(field.Names) > 0 && field.Names[0].Name == "_"
}

func isDetachComment(text string) bool {
	body := strings.TrimLeft(text, "/# \t")
	return strings.HasPrefix(body, "detach:")
}

func hasContextParam(signature *ast.FuncType) bool {
	for _, field := range signature.Params.List {
		if isContextType(field.Type) {
			return true
		}
	}
	return false
}

func isContextType(expr ast.Expr) bool {
	return selectorIs(expr, "context", "Context")
}

func isRootContextCall(call *ast.CallExpr) bool {
	return selectorIs(call.Fun, "context", "Background") ||
		selectorIs(call.Fun, "context", "TODO")
}

func selectorIs(expr ast.Expr, pkg, name string) bool {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != name {
		return false
	}
	ident, ok := selector.X.(*ast.Ident)
	return ok && ident.Name == pkg
}

func onlyTestingBefore(signature *ast.FuncType, limit int) bool {
	index := 0
	for _, field := range signature.Params.List {
		if index >= limit {
			break
		}
		if !isTestingType(field.Type) {
			return false
		}
		index += max(len(field.Names), 1)
	}
	return true
}

func isTestingType(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := selector.X.(*ast.Ident)
	return ok && ident.Name == "testing"
}
