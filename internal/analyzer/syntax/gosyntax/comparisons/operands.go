package comparisons

import (
	"go/ast"
	"go/token"
)

func comparedField(operand ast.Expr, chainOp token.Token) (*ast.SelectorExpr, bool) {
	wantOp, negatedEqual := token.EQL, false
	if chainOp == token.LOR {
		wantOp, negatedEqual = token.NEQ, true
	}
	if not, ok := operand.(*ast.UnaryExpr); ok && not.Op == token.NOT {
		if !negatedEqual {
			return nil, false
		}
		return equalCallField(ast.Unparen(not.X))
	}
	if binary, ok := operand.(*ast.BinaryExpr); ok && binary.Op == wantOp {
		return fieldOperand(binary)
	}
	if negatedEqual {
		return nil, false
	}
	return equalCallField(operand)
}

func equalCallField(expr ast.Expr) (*ast.SelectorExpr, bool) {
	const equalName = "Equal"
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || method.Sel.Name != equalName {
		return nil, false
	}
	field, ok := method.X.(*ast.SelectorExpr)
	return field, ok
}

func fieldOperand(binary *ast.BinaryExpr) (*ast.SelectorExpr, bool) {
	if isZeroLiteral(binary.X) || isZeroLiteral(binary.Y) {
		return nil, false
	}
	if field, ok := binary.X.(*ast.SelectorExpr); ok {
		return field, true
	}
	// The value under test sits on the left; the right side holds what it is compared to, often
	// another table row field, so it counts only behind a literal on the left.
	if _, literal := ast.Unparen(binary.X).(*ast.BasicLit); !literal {
		return nil, false
	}
	field, ok := binary.Y.(*ast.SelectorExpr)
	return field, ok
}

func isZeroLiteral(expr ast.Expr) bool {
	switch literal := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return literal.Name == "nil" || literal.Name == "false"
	case *ast.BasicLit:
		return literal.Value == `""` || literal.Value == "0" || literal.Value == "``"
	}
	return false
}
