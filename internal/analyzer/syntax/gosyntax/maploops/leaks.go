package maploops

import (
	"go/ast"
	"go/types"
	"slices"
)

func isWrite(name string) bool {
	switch name {
	case "Write", "WriteString", "WriteTo", "Encode", "Marshal", "MarshalIndent",
		"Fprint", "Fprintf", "Fprintln", "Print", "Printf", "Println", "JSON":
		return true
	}
	return false
}

func isJoin(name string) bool {
	switch name {
	case "Join", "Sprint", "Sprintf", "Sprintln":
		return true
	}
	return false
}

func calleeName(call *ast.CallExpr) string {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Name
	case *ast.SelectorExpr:
		return fun.Sel.Name
	}
	return ""
}

func anyCall(*ast.CallExpr) bool { return true }

func sizeCall(call *ast.CallExpr) bool {
	return isBuiltin(call, "len") || isBuiltin(call, "cap")
}

func mentions(expr ast.Node, target string, skip func(*ast.CallExpr) bool) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if found {
			return false
		}
		switch typed := node.(type) {
		case *ast.CallExpr:
			return !skip(typed)
		case *ast.SelectorExpr:
			found = types.ExprString(typed) == target || mentions(typed.X, target, skip)
			return false
		case *ast.Ident:
			found = typed.Name == target
		}
		return !found
	})
	return found
}

func callMentions(call *ast.CallExpr, target string) bool {
	if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && mentions(sel.X, target, sizeCall) {
		return true
	}
	return slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
		return mentions(arg, target, sizeCall)
	})
}
