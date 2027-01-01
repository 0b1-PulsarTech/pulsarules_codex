package holds

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/holdstate"
)

func (run *scan) use(ident *ast.Ident) {
	if ident.Obj == nil {
		return
	}
	declared := ident.Obj.Pos()
	state := holdstate.Of(run.locals, declared)
	// A use from a literal inside the declaring function hands the value to that literal.
	if !run.isLocal(declared) {
		state.Drop()
		return
	}
	var child ast.Expr = ident
	depth := len(run.stack) - 1
	for ; depth >= 0; depth-- {
		paren, isParen := run.stack[depth].(*ast.ParenExpr)
		if !isParen {
			break
		}
		child = paren
	}
	// A goroutine still has the value when the opening function goes on.
	if run.isSpawned() {
		state.Drop()
		return
	}
	switch parent := run.stack[depth].(type) {
	case *ast.SelectorExpr:
		if call, isCall := run.stack[depth-1].(*ast.CallExpr); isCall && call.Fun == parent {
			state.Use(parent.Sel.Name)
			return
		}
		state.Take(parent.Sel.Name)
	case *ast.CallExpr:
		if !slices.Contains(parent.Args, child) {
			state.Drop()
		}
		state.Give(run.givenPath(parent, depth))
	default:
		if !isInert(parent, child) {
			state.Drop()
		}
	}
}

func (run *scan) isSpawned() bool {
	for _, node := range slices.Backward(run.stack) {
		switch node.(type) {
		case *ast.GoStmt:
			return true
		case *ast.BlockStmt:
			return false
		}
	}
	return false
}

func isInert(parent ast.Node, child ast.Expr) bool {
	// A comparison reads nothing of the value and a new write into the name is not a use.
	switch typed := parent.(type) {
	case *ast.BinaryExpr:
		return typed.Op == token.EQL || typed.Op == token.NEQ
	case *ast.AssignStmt:
		return slices.Contains(typed.Lhs, child)
	case *ast.ValueSpec:
		name, isName := child.(*ast.Ident)
		return isName && slices.Contains(typed.Names, name)
	}
	return false
}

func (run *scan) givenPath(call *ast.CallExpr, depth int) string {
	path := run.callee(call).CalleePath()
	if path == "" || depth < 2 {
		return path
	}
	// A method chained on the result names the pair, as in a decoder that decodes at once.
	member, isMember := run.stack[depth-1].(*ast.SelectorExpr)
	outer, isCall := run.stack[depth-2].(*ast.CallExpr)
	if isMember && isCall && outer.Fun == member {
		return path + "()." + member.Sel.Name
	}
	return path
}
