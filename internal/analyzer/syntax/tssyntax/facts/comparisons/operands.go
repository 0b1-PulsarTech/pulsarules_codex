package comparisons

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) comparedField(operand *ast.Node, chainOp ast.Kind) (syntax.ComparedField, bool) {
	if operand.Kind != ast.KindBinaryExpression {
		return syntax.ComparedField{}, false
	}
	binary := operand.AsBinaryExpression()
	op := binary.OperatorToken.Kind
	isEqual := op == ast.KindEqualsEqualsEqualsToken || op == ast.KindEqualsEqualsToken
	isNotEqual := op == ast.KindExclamationEqualsEqualsToken || op == ast.KindExclamationEqualsToken
	isAnd := chainOp == ast.KindAmpersandAmpersandToken
	if isAnd && !isEqual || !isAnd && !isNotEqual {
		return syntax.ComparedField{}, false
	}
	left, right := ast.SkipParentheses(binary.Left), ast.SkipParentheses(binary.Right)
	if isZero(left) || isZero(right) {
		return syntax.ComparedField{}, false
	}
	if left.Kind == ast.KindPropertyAccessExpression {
		return run.field(left), true
	}
	if isLiteral(left) && right.Kind == ast.KindPropertyAccessExpression {
		return run.field(right), true
	}
	return syntax.ComparedField{}, false
}

func (run *scan) field(access *ast.Node) syntax.ComparedField {
	selector := access.AsPropertyAccessExpression()
	root := ast.SkipParentheses(selector.Expression)
	return syntax.ComparedField{
		Root:  run.text[scanner.SkipTrivia(run.text, root.Pos()):root.End()],
		Field: selector.Name().Text(),
	}
}

func isLiteral(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindNumericLiteral, ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return true
	}
	return false
}

func isZero(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindNullKeyword, ast.KindFalseKeyword:
		return true
	case ast.KindIdentifier:
		return node.Text() == "undefined"
	case ast.KindNumericLiteral, ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return node.Text() == "0" || node.Text() == ""
	}
	return false
}
