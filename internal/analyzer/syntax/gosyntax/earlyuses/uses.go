package earlyuses

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func (run *reader) unit(node ast.Node) {
	run.stack = run.stack[:0]
	ast.Inspect(node, func(child ast.Node) bool {
		if child == nil {
			run.stack = run.stack[:len(run.stack)-1]
			return true
		}
		switch typed := child.(type) {
		case *ast.FuncLit:
			run.capture(typed)
			return false
		case *ast.AssignStmt:
			run.assign(typed)
		case *ast.ValueSpec:
			run.declare(typed)
		case *ast.Ident:
			run.read(typed)
		}
		run.stack = append(run.stack, child)
		return true
	})
	run.track.EndStatement()
}

func (run *reader) capture(lit *ast.FuncLit) {
	run.queued = append(run.queued, lit)
	ast.Inspect(lit, func(node ast.Node) bool {
		if ident, isName := node.(*ast.Ident); isName && ident.Obj != nil &&
			(ident.Obj.Pos() < lit.Pos() || ident.Obj.Pos() > lit.End()) {
			run.held[key(ident)] = true
			run.track.Drop(key(ident))
		}
		return true
	})
}

func (run *reader) read(ident *ast.Ident) {
	// No read reaches a pair while none waits, and most reads happen then.
	if run.track.IsIdle() || ident.Name == "_" {
		return
	}
	var child ast.Expr = ident
	depth := len(run.stack) - 1
	for ; depth >= 0; depth-- {
		outer, isSame := sameValue(run.stack[depth], child)
		if !isSame {
			break
		}
		child = outer
	}
	var parent ast.Node
	if depth >= 0 {
		parent = run.stack[depth]
	}
	if isNameOnly(parent, child) {
		return
	}
	name := key(ident)
	run.track.ReadError(name)
	// A deferred call runs at the end, past the check.
	if run.isDeferred(parent, depth) {
		return
	}
	use := failures.Use{Line: run.fset.Position(ident.Pos()).Line}
	if ident == run.bare || !run.classify(&use, parent, child, depth) {
		run.track.Drop(name)
		return
	}
	run.track.ReadValue(name, use)
}

func isNameOnly(parent ast.Node, child ast.Expr) bool {
	// A place or a member is named here and nothing is read.
	switch typed := parent.(type) {
	case *ast.SelectorExpr:
		return typed.X != child
	case *ast.KeyValueExpr:
		return typed.Key == child
	case *ast.ValueSpec:
		name, isName := child.(*ast.Ident)
		return isName && slices.Contains(typed.Names, name)
	case *ast.AssignStmt:
		return (typed.Tok == token.ASSIGN || typed.Tok == token.DEFINE) &&
			slices.Contains(typed.Lhs, child)
	case *ast.BranchStmt:
		return true
	}
	return false
}
