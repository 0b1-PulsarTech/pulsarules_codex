package errortexts

import (
	"go/ast"
	"slices"
)

type visitKey struct {
	scope *scope
	name  string
}

func (run *scan) sourceOf(expr ast.Expr, stack []*scope) (string, bool) {
	return run.sourceOfSeen(expr, stack, map[visitKey]bool{})
}

func (run *scan) sourceOfSeen(
	expr ast.Expr, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	expr = ast.Unparen(expr)
	switch typed := expr.(type) {
	case *ast.CallExpr:
		return run.callSource(typed, stack, visiting)
	case *ast.Ident:
		return run.aliasSource(typed.Name, stack, visiting)
	}
	return "", false
}

func (run *scan) callSource(
	call *ast.CallExpr, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if sel.Sel.Name == "Error" && len(call.Args) == 0 {
		return chainName(sel.X)
	}
	if len(call.Args) != 1 || !run.isStringsTrim(sel) {
		return "", false
	}
	return run.sourceOfSeen(call.Args[0], stack, visiting)
}

func (run *scan) isStringsTrim(sel *ast.SelectorExpr) bool {
	switch sel.Sel.Name {
	case "ToLower", "ToUpper", "TrimSpace":
	default:
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok || ident.Obj != nil {
		return false
	}
	if imported, found := run.imports[ident.Name]; found {
		return imported == "strings"
	}
	return ident.Name == "strings"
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

func (run *scan) aliasSource(
	name string, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	for idx, held := range slices.Backward(stack) {
		item := held.assignments[name]
		if item == nil {
			continue
		}
		if item.count != 1 || item.rhs == nil {
			return "", false
		}
		key := visitKey{scope: held, name: name}
		if visiting[key] {
			return "", false
		}
		visiting[key] = true
		source, ok := run.sourceOfSeen(item.rhs, stack[:idx+1], visiting)
		delete(visiting, key)
		return source, ok
	}
	return "", false
}
