package calls

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func multiTargets(file *ast.File) map[*ast.CallExpr][]string {
	targets := map[*ast.CallExpr][]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) < 2 || len(assign.Rhs) != 1 {
			return true
		}
		call, isCall := assign.Rhs[0].(*ast.CallExpr)
		if !isCall {
			return true
		}
		for _, lhs := range assign.Lhs {
			if name, isIdent := lhs.(*ast.Ident); isIdent && name.Name != "_" {
				targets[call] = append(targets[call], name.Name)
			}
		}
		return true
	})
	return targets
}

func (run *scan) escapes(node ast.Node) {
	if _, isCall := node.(*ast.CallExpr); isCall {
		return
	}
	for _, expr := range producedValues(node) {
		if name, ok := directIdent(expr); ok {
			run.facts.Escapes = append(run.facts.Escapes, syntax.Escape{
				Line: run.line(expr.Pos()), Name: name,
			})
		}
	}
}

func directIdent(expr ast.Expr) (string, bool) {
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = ast.Unparen(unary.X)
	}
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return "", false
	}
	return ident.Name, true
}
