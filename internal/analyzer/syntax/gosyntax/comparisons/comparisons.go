package comparisons

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapComparisons

func Collect(fset *token.FileSet, file *ast.File) []syntax.Comparison {
	var found []syntax.Comparison
	inner := map[*ast.BinaryExpr]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		chain, ok := node.(*ast.BinaryExpr)
		if !ok || inner[chain] || (chain.Op != token.LOR && chain.Op != token.LAND) {
			return true
		}
		var operands []syntax.ComparedField
		for _, operand := range flatten(chain, chain.Op, inner) {
			if field, isField := comparedField(operand, chain.Op); isField {
				operands = append(operands, syntax.ComparedField{
					Root:  types.ExprString(field.X),
					Field: field.Sel.Name,
				})
			}
		}
		if len(operands) > 0 {
			found = append(found, syntax.Comparison{
				Line:     fset.Position(chain.Pos()).Line,
				Op:       chain.Op.String(),
				Operands: operands,
			})
		}
		return true
	})
	return found
}

func flatten(expr ast.Expr, op token.Token, inner map[*ast.BinaryExpr]bool) []ast.Expr {
	expr = ast.Unparen(expr)
	binary, ok := expr.(*ast.BinaryExpr)
	if !ok || binary.Op != op {
		return []ast.Expr{expr}
	}
	inner[binary] = true
	return append(flatten(binary.X, op, inner), flatten(binary.Y, op, inner)...)
}
