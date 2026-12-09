package valuedecls

import "go/ast"

func initKind(vs *ast.ValueSpec, idx int) string {
	var value ast.Expr
	switch {
	case len(vs.Values) == len(vs.Names):
		value = vs.Values[idx]
	case len(vs.Values) == 1:
		value = vs.Values[0]
	default:
		return ""
	}
	switch ast.Unparen(value).(type) {
	case *ast.CallExpr:
		return "call"
	case *ast.CompositeLit:
		return "composite"
	default:
		return "literal"
	}
}
