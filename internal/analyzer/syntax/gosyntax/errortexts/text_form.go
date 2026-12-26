package errortexts

import (
	"go/ast"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

func (run *scan) sourceOf(
	expr ast.Expr, stack textalias.Stack[ast.Expr], at int,
) (string, bool) {
	expr = ast.Unparen(expr)
	switch typed := expr.(type) {
	case *ast.CallExpr:
		return run.callSource(typed, stack)
	case *ast.Ident:
		return stack.Source(typed.Name, at, func(
			value ast.Expr, outer textalias.Stack[ast.Expr],
		) (string, bool) {
			return run.sourceOf(value, outer, int(value.Pos()))
		})
	}
	return "", false
}

func (run *scan) callSource(
	call *ast.CallExpr, stack textalias.Stack[ast.Expr],
) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if sel.Sel.Name == "Error" && len(call.Args) == 0 {
		return chainName(sel.X)
	}
	if len(call.Args) != 1 || !run.isStringsFunc(sel, "ToLower", "ToUpper", "TrimSpace") {
		return "", false
	}
	return run.sourceOf(call.Args[0], stack, int(call.Args[0].Pos()))
}

func (run *scan) isStringsFunc(sel *ast.SelectorExpr, names ...string) bool {
	if !slices.Contains(names, sel.Sel.Name) {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok || ident.Obj != nil {
		return false
	}
	return run.imports[ident.Name] == "strings"
}

func chainName(expr ast.Expr) (string, bool) {
	expr = ast.Unparen(expr)
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name, true
	case *ast.SelectorExpr:
		base, ok := chainName(typed.X)
		if !ok {
			return "", false
		}
		return base + "." + typed.Sel.Name, true
	}
	return "", false
}
