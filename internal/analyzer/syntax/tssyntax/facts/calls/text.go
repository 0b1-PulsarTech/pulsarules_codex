package calls

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func textFacts(node *ast.Node) (lead, trail string, isText bool) {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		text := node.Text()
		return text, text, true
	case ast.KindTemplateExpression:
		template := node.AsTemplateExpression()
		spans := template.TemplateSpans.Nodes
		tail := spans[len(spans)-1].AsTemplateSpan().Literal.Text()
		return template.Head.Text(), tail, true
	default:
		return "", "", false
	}
}

func interpolated(node *ast.Node) bool {
	node = unparen(node)
	switch node.Kind {
	case ast.KindTemplateExpression:
		return true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		return binary.OperatorToken.Kind == ast.KindPlusToken && holdsText(node) &&
			!isConstant(node)
	}
	return false
}

func holdsText(node *ast.Node) bool {
	node = unparen(node)
	if node.Kind == ast.KindBinaryExpression {
		binary := node.AsBinaryExpression()
		return holdsText(binary.Left) || holdsText(binary.Right)
	}
	_, _, isText := textFacts(node)
	return isText
}

func isConstant(node *ast.Node) bool {
	node = unparen(node)
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral, ast.KindNumericLiteral:
		return true
	case ast.KindIdentifier:
		return node.Text() == strings.ToUpper(node.Text())
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		return isConstant(binary.Left) && isConstant(binary.Right)
	}
	return false
}
