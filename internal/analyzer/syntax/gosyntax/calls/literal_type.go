package calls

import "go/ast"

func literalType(expr ast.Expr) ast.Expr {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return typed.X
	case *ast.IndexListExpr:
		return typed.X
	default:
		return typed
	}
}
