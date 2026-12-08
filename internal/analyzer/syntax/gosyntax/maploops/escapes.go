package maploops

import (
	"go/ast"
	"go/types"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *walker) escapes(node ast.Node, target string) []escape {
	switch typed := node.(type) {
	case *ast.ReturnStmt:
		if run.returns(typed, target) {
			return []escape{{pos: typed.Pos(), kind: syntax.LeakReturn, detail: "return"}}
		}
	case *ast.CallExpr:
		return sinkEscape(typed, target)
	case *ast.RangeStmt:
		if types.ExprString(typed.X) == target {
			return rangedWrites(typed)
		}
	}
	return nil
}

func (run *walker) returns(stmt *ast.ReturnStmt, target string) bool {
	if len(stmt.Results) == 0 {
		return run.named[rootOf(target)]
	}
	return slices.ContainsFunc(stmt.Results, func(expr ast.Expr) bool {
		return mentions(expr, target, anyCall)
	})
}

func sinkEscape(call *ast.CallExpr, target string) []escape {
	name := calleeName(call)
	kind := syntax.LeakWrite
	if isJoin(name) {
		kind = syntax.LeakJoin
	} else if !isWrite(name) {
		return nil
	}
	if !slices.ContainsFunc(
		call.Args,
		func(arg ast.Expr) bool { return mentions(arg, target, sizeCall) },
	) {
		return nil
	}
	return []escape{{pos: call.Pos(), kind: kind, detail: types.ExprString(call.Fun)}}
}

func rangedWrites(loop *ast.RangeStmt) []escape {
	var found []escape
	ast.Inspect(loop.Body, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)
		if isCall && isWrite(calleeName(call)) {
			found = append(found, escape{
				pos: loop.Pos(), kind: syntax.LeakWrite, detail: types.ExprString(call.Fun),
			})
		}
		return true
	})
	return found
}
