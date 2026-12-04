package sends

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapSends

func Collect(fset *token.FileSet, file *ast.File) []syntax.Send {
	var found []syntax.Send
	var stack []ast.Node
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if send, ok := node.(*ast.SendStmt); ok {
			found = append(found, build(fset, send, stack))
		}
		stack = append(stack, node)
		return true
	})
	return found
}

func build(fset *token.FileSet, send *ast.SendStmt, parents []ast.Node) syntax.Send {
	built := syntax.Send{
		Line:    fset.Position(send.Pos()).Line,
		Channel: types.ExprString(send.Chan),
		Guard:   guard(send, parents),
	}
	if loop := enclosingRange(parents); loop != nil {
		built.LoopRanged = types.ExprString(loop.X)
		built.LoopBinding = bindings(loop)
	}
	return built
}

func guard(send *ast.SendStmt, parents []ast.Node) syntax.SelectGuard {
	if len(parents) == 0 {
		return syntax.SendBare
	}
	clause, isCase := parents[len(parents)-1].(*ast.CommClause)
	if !isCase || clause.Comm != ast.Stmt(send) {
		return syntax.SendBare
	}
	for _, parent := range slices.Backward(parents) {
		selected, isSelect := parent.(*ast.SelectStmt)
		if !isSelect {
			continue
		}
		if hasDefault(selected) {
			return syntax.SendWithDefault
		}
		return syntax.SendInSelect
	}
	return syntax.SendBare
}

func hasDefault(selected *ast.SelectStmt) bool {
	for _, stmt := range selected.Body.List {
		if clause, ok := stmt.(*ast.CommClause); ok && clause.Comm == nil {
			return true
		}
	}
	return false
}

func enclosingRange(parents []ast.Node) *ast.RangeStmt {
	for _, parent := range slices.Backward(parents) {
		switch typed := parent.(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return nil
		case *ast.RangeStmt:
			return typed
		}
	}
	return nil
}

func bindings(loop *ast.RangeStmt) []string {
	var names []string
	for _, expr := range []ast.Expr{loop.Key, loop.Value} {
		if ident, ok := expr.(*ast.Ident); ok && ident.Name != "_" {
			names = append(names, ident.Name)
		}
	}
	return names
}
