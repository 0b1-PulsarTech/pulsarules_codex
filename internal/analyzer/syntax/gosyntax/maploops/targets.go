package maploops

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

func rootOf(target string) string {
	root, _, _ := strings.Cut(target, ".")
	return root
}

func appendTargets(loop *ast.RangeStmt) []string {
	inside := declaredIn(loop.Body)
	once := singleShots(loop.Body)
	var targets []string
	ast.Inspect(loop.Body, func(node ast.Node) bool {
		if _, isLit := node.(*ast.FuncLit); isLit {
			return false
		}
		assign, isAssign := node.(*ast.AssignStmt)
		if !isAssign || assign.Tok != token.ASSIGN {
			return true
		}
		target, ok := appended(assign)
		if ok && !once[assign] && !inside[rootOf(target)] && !slices.Contains(targets, target) {
			targets = append(targets, target)
		}
		return true
	})
	return targets
}

func appended(assign *ast.AssignStmt) (string, bool) {
	if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return "", false
	}
	call, isCall := assign.Rhs[0].(*ast.CallExpr)
	if !isCall || len(call.Args) == 0 || !isBuiltin(call, "append") {
		return "", false
	}
	switch assign.Lhs[0].(type) {
	case *ast.Ident, *ast.SelectorExpr:
	default:
		return "", false
	}
	target := types.ExprString(assign.Lhs[0])
	return target, target == types.ExprString(call.Args[0])
}

func isBuiltin(call *ast.CallExpr, name string) bool {
	ident, isIdent := call.Fun.(*ast.Ident)
	return isIdent && ident.Name == name
}

func declaredIn(body *ast.BlockStmt) map[string]bool {
	declared := make(map[string]bool)
	ast.Inspect(body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.AssignStmt:
			if typed.Tok != token.DEFINE {
				return true
			}
			for _, lhs := range typed.Lhs {
				if ident, isIdent := lhs.(*ast.Ident); isIdent {
					declared[ident.Name] = true
				}
			}
		case *ast.ValueSpec:
			for _, name := range typed.Names {
				declared[name.Name] = true
			}
		}
		return true
	})
	return declared
}
