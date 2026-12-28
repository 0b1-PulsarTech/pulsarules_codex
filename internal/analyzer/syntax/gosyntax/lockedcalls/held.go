package lockedcalls

import (
	"go/ast"
	"go/types"
	"slices"
)

func exits(stmt ast.Stmt) bool {
	switch typed := stmt.(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	case *ast.ExprStmt:
		call, ok := typed.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		name, ok := call.Fun.(*ast.Ident)
		return ok && name.Name == "panic"
	}
	return false
}

func lockCall(expr ast.Expr) (lock, method string) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return "", ""
	}
	member, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	switch member.Sel.Name {
	case "Lock", "Unlock", "RLock", "RUnlock":
		return types.ExprString(member.X), member.Sel.Name
	}
	return "", ""
}

func without(held []string, lock string) []string {
	idx := slices.Index(held, lock)
	if idx < 0 {
		return held
	}
	return slices.Delete(slices.Clone(held), idx, idx+1)
}

func both(left, right []string) []string {
	return slices.DeleteFunc(slices.Clone(left), func(lock string) bool {
		return !slices.Contains(right, lock)
	})
}
