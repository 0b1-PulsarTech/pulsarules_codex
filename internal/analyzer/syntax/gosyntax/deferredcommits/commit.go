package deferredcommits

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

func bindFinisher(finishers map[string]bool, targets, values []ast.Expr) {
	if len(values) != 1 {
		return
	}
	call, isCall := values[0].(*ast.CallExpr)
	switch {
	case !isCall:
	case len(targets) > 1 && beginsTransaction(calleeName(call)):
		// Every result but the trailing error: the finisher may follow a context or a scope.
		for _, target := range targets[:len(targets)-1] {
			if ident, isName := target.(*ast.Ident); isName {
				finishers[ident.Name] = true
			}
		}
	case len(targets) == 1 && wrapsBegun(finishers, call):
		if ident, isName := targets[0].(*ast.Ident); isName {
			finishers[ident.Name] = true
		}
	}
}

func wrapsBegun(finishers map[string]bool, call *ast.CallExpr) bool {
	name := calleeName(call)
	return (name == "Finish" || name == "NewScope") &&
		slices.ContainsFunc(call.Args, func(argument ast.Expr) bool {
			ident, isName := argument.(*ast.Ident)
			return isName && finishers[ident.Name]
		})
}

func bindDeclared(finishers map[string]bool, spec *ast.ValueSpec) {
	if lastName(spec.Type) != "OnFinishFunc" {
		return
	}
	for _, name := range spec.Names {
		finishers[name.Name] = true
	}
}

func beginsTransaction(name string) bool {
	opened, isBegin := strings.CutPrefix(strings.ToLower(name), "begin")
	if !isBegin || opened == "" {
		return isBegin
	}
	return slices.ContainsFunc(
		[]string{"tx", "transaction", "scope", "savepoint", "write"},
		func(kind string) bool { return strings.Contains(opened, kind) },
	)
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
			walk.commits = append(walk.commits, commitSite{
				pos:         call.Pos(),
				passesError: slices.ContainsFunc(call.Args, walk.isError),
			})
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
