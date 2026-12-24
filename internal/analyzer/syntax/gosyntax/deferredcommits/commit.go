package deferredcommits

import (
	"go/ast"
	"go/token"
	"slices"
)

func bindFinisher(finishers map[string]bool, targets, values []ast.Expr) {
	if len(values) != 1 || len(targets) == 0 {
		return
	}
	call, isCall := values[0].(*ast.CallExpr)
	ident, isName := targets[0].(*ast.Ident)
	if isCall && isName && calleeName(call) == "BeginTx" {
		finishers[ident.Name] = true
	}
}

func (walk *walker) scan(root ast.Node, isNilPath bool) {
	if root == nil {
		return
	}
	inOwnBody(root, func(node ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		if isNilPath && isCommitMethod(call) || walk.isFinish(call, isNilPath) {
			walk.commits = append(walk.commits, call.Pos())
		}
	})
}

func isCommitMethod(call *ast.CallExpr) bool {
	_, isMethod := call.Fun.(*ast.SelectorExpr)
	return isMethod && calleeName(call) == "Commit"
}

func (walk *walker) isFinish(call *ast.CallExpr, isNilPath bool) bool {
	if !walk.isFinisher(call.Fun) {
		return false
	}
	return slices.ContainsFunc(call.Args, func(argument ast.Expr) bool {
		if walk.isError(argument) || isNilPath && isIdent(argument, "true") {
			return true
		}
		compared, ok := ast.Unparen(argument).(*ast.BinaryExpr)
		return ok && compared.Op == token.EQL && walk.isNilCompare(compared)
	})
}

func (walk *walker) isFinisher(fun ast.Expr) bool {
	if selector, ok := fun.(*ast.SelectorExpr); ok {
		ident, isName := selector.X.(*ast.Ident)
		return isName && selector.Sel.Name == "Finish" && walk.finishers[ident.Name]
	}
	ident, ok := fun.(*ast.Ident)
	return ok && walk.finishers[ident.Name]
}
