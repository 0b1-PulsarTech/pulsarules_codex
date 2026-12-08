package maploops

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type escape struct {
	pos    token.Pos
	kind   syntax.LeakKind
	detail string
}

func (run *walker) flow(loop *ast.RangeStmt, target string) syntax.LoopAppend {
	var leaks []escape
	var sorts []token.Pos
	ast.Inspect(run.body, func(node ast.Node) bool {
		if node == nil || node.End() <= loop.End() {
			return false
		}
		if _, isLit := node.(*ast.FuncLit); isLit {
			return false
		}
		leaks = append(leaks, run.escapes(node, target)...)
		if call, isCall := node.(*ast.CallExpr); isCall && isSortName(types.ExprString(call.Fun)) &&
			callMentions(call, target) {
			sorts = append(sorts, call.Pos())
		}
		return true
	})
	return run.summary(loop, target, leaks, sorts)
}

func (run *walker) summary(
	loop *ast.RangeStmt, target string, leaks []escape, sorts []token.Pos,
) syntax.LoopAppend {
	built := syntax.LoopAppend{Target: target, Line: run.fset.Position(loop.Pos()).Line}
	var first escape
	for _, leak := range leaks {
		if first.pos == token.NoPos || leak.pos < first.pos {
			first = leak
		}
	}
	if first.pos != token.NoPos {
		built.Leak, built.LeakDetail = first.kind, first.detail
		built.LeakLine = run.fset.Position(first.pos).Line
	}
	for _, at := range sorts {
		built.Sorted = built.Sorted || first.pos == token.NoPos || at < first.pos
	}
	return built
}
