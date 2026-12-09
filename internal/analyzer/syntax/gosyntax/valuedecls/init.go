package valuedecls

import (
	"go/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
)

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

func sentinelCtor(scan specScan, idx int) string {
	if idx >= len(scan.spec.Values) {
		return ""
	}
	call, isCall := scan.spec.Values[idx].(*ast.CallExpr)
	if isCall && goast.PkgCall(scan.tree, call, "errors", "New") {
		return "errors.New"
	}
	return ""
}
