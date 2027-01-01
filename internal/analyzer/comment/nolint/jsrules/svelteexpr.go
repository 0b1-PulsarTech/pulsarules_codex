package jsrules

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

type codeSet func(code string) bool

func noCodes(string) bool { return false }

func union(left, right codeSet) codeSet {
	return func(code string) bool { return left(code) || right(code) }
}

func (reader *warningReader) matches(node *ast.Node) codeSet {
	switch node.Kind {
	case ast.KindParenthesizedExpression:
		return reader.matches(node.Expression())
	case ast.KindPrefixUnaryExpression:
		if unary := node.AsPrefixUnaryExpression(); unary.Operator == ast.KindExclamationToken {
			return reader.falsifies(unary.Operand)
		}
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindEqualsEqualsEqualsToken, ast.KindEqualsEqualsToken:
			return reader.comparesCode(binary)
		case ast.KindBarBarToken:
			return union(reader.matches(binary.Left), reader.matches(binary.Right))
		default:
		}
	case ast.KindCallExpression:
		return reader.callMatches(node)
	default:
	}
	return noCodes
}

func (reader *warningReader) falsifies(node *ast.Node) codeSet {
	switch node.Kind {
	case ast.KindFalseKeyword:
		return func(string) bool { return true }
	case ast.KindParenthesizedExpression:
		return reader.falsifies(node.Expression())
	case ast.KindPrefixUnaryExpression:
		if unary := node.AsPrefixUnaryExpression(); unary.Operator == ast.KindExclamationToken {
			return reader.matches(unary.Operand)
		}
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindExclamationEqualsEqualsToken, ast.KindExclamationEqualsToken:
			return reader.comparesCode(binary)
		case ast.KindAmpersandAmpersandToken:
			return union(reader.falsifies(binary.Left), reader.falsifies(binary.Right))
		default:
		}
	default:
	}
	return noCodes
}

func (reader *warningReader) comparesCode(binary *ast.BinaryExpression) codeSet {
	other := binary.Right
	if !reader.isCode(binary.Left) {
		if !reader.isCode(binary.Right) {
			return noCodes
		}
		other = binary.Left
	}
	want, isString := stringValue(reader.module.resolve(other))
	return func(code string) bool { return isString && code == want }
}

func (reader *warningReader) callMatches(call *ast.Node) codeSet {
	callee := call.Expression()
	arguments := call.Arguments()
	if callee.Kind != ast.KindPropertyAccessExpression || len(arguments) != 1 {
		return noCodes
	}
	receiver := callee.Expression()
	switch callee.Name().Text() {
	case "startsWith":
		if prefix, isString := stringValue(arguments[0]); isString && reader.isCode(receiver) {
			return func(code string) bool { return strings.HasPrefix(code, prefix) }
		}
	case "includes", "has":
		if reader.isCode(arguments[0]) {
			listed := reader.module.listed(receiver)
			return func(code string) bool { return slices.Contains(listed, code) }
		}
	}
	return noCodes
}

func (reader *warningReader) isCode(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindIdentifier:
		return reader.code != "" && node.Text() == reader.code
	case ast.KindPropertyAccessExpression:
		base := node.Expression()
		return base.Kind == ast.KindIdentifier && reader.warning != "" &&
			base.Text() == reader.warning && node.Name().Text() == "code"
	default:
		return false
	}
}

func (module *jsModule) listed(node *ast.Node) []string {
	node = module.resolve(node)
	if node != nil && node.Kind == ast.KindNewExpression && len(node.Arguments()) == 1 {
		node = module.resolve(node.Arguments()[0])
	}
	if node == nil || node.Kind != ast.KindArrayLiteralExpression {
		return nil
	}
	var values []string
	for _, element := range node.Elements() {
		if value, isString := stringValue(element); isString {
			values = append(values, value)
		}
	}
	return values
}

func stringValue(node *ast.Node) (value string, isString bool) {
	if node == nil || (node.Kind != ast.KindStringLiteral &&
		node.Kind != ast.KindNoSubstitutionTemplateLiteral) {
		return "", false
	}
	return node.Text(), true
}
