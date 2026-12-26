package nilguards

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

type polarity string

const (
	present polarity = "present"
	absent  polarity = "absent"
)

func (run *scan) compared(cond *ast.Node, want polarity) []string {
	switch cond.Kind {
	case ast.KindIdentifier, ast.KindPropertyAccessExpression:
		if want == present {
			return []string{run.sourceOf(cond)}
		}
	case ast.KindParenthesizedExpression:
		return run.compared(cond.Expression(), want)
	case ast.KindPrefixUnaryExpression:
		prefix := cond.AsPrefixUnaryExpression()
		if want == absent && prefix.Operator == ast.KindExclamationToken {
			return run.compared(prefix.Operand, present)
		}
	case ast.KindBinaryExpression:
		binary := cond.AsBinaryExpression()
		if isJoin(binary, want) {
			return slices.Concat(
				run.compared(binary.Left, want), run.compared(binary.Right, want),
			)
		}
		if isEquality(binary, want) {
			return run.besideNull(binary)
		}
	}
	return nil
}

func (run *scan) besideNull(binary *ast.BinaryExpression) []string {
	if isNull(binary.Right) {
		return []string{run.sourceOf(binary.Left)}
	}
	if isNull(binary.Left) {
		return []string{run.sourceOf(binary.Right)}
	}
	return nil
}

func isJoin(binary *ast.BinaryExpression, want polarity) bool {
	operator := binary.OperatorToken.Kind
	if want == present {
		return operator == ast.KindAmpersandAmpersandToken
	}
	return operator == ast.KindBarBarToken
}

func isEquality(binary *ast.BinaryExpression, want polarity) bool {
	switch binary.OperatorToken.Kind {
	case ast.KindExclamationEqualsToken, ast.KindExclamationEqualsEqualsToken:
		return want == present
	case ast.KindEqualsEqualsToken, ast.KindEqualsEqualsEqualsToken:
		return want == absent
	}
	return false
}

func isNull(node *ast.Node) bool {
	return node.Kind == ast.KindNullKeyword ||
		(node.Kind == ast.KindIdentifier && node.Text() == "undefined")
}
