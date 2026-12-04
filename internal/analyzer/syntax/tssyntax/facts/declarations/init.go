package declarations

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func unwrap(expr *ast.Node) *ast.Node {
	for expr != nil {
		switch expr.Kind {
		case ast.KindParenthesizedExpression, ast.KindNonNullExpression,
			ast.KindSatisfiesExpression:
			expr = expr.Expression()
		case ast.KindAsExpression:
			if isConstAssertion(expr) {
				return expr
			}
			expr = expr.Expression()
		default:
			return expr
		}
	}
	return nil
}

func isConstAssertion(expr *ast.Node) bool {
	typed := expr.Type()
	if typed == nil || typed.Kind != ast.KindTypeReference {
		return false
	}
	name := typed.AsTypeReferenceNode().TypeName
	return name != nil && name.Kind == ast.KindIdentifier && name.Text() == "const"
}

func isFunction(expr *ast.Node) bool {
	return expr != nil &&
		(expr.Kind == ast.KindArrowFunction || expr.Kind == ast.KindFunctionExpression)
}

func initKind(init *ast.Node) string {
	if init == nil {
		return ""
	}
	switch init.Kind {
	case ast.KindCallExpression:
		if isFreeze(init) {
			return "literal"
		}
		return "call"
	case ast.KindNewExpression, ast.KindAwaitExpression, ast.KindTaggedTemplateExpression:
		return "call"
	case ast.KindArrayLiteralExpression, ast.KindObjectLiteralExpression:
		return "composite"
	}
	return "literal"
}

func calleeOf(init *ast.Node) string {
	if init == nil || (init.Kind != ast.KindNewExpression && init.Kind != ast.KindCallExpression) {
		return ""
	}
	callee := init.Expression()
	if callee == nil {
		return ""
	}
	switch callee.Kind {
	case ast.KindPropertyAccessExpression:
		return callee.Name().Text()
	case ast.KindIdentifier:
		return callee.Text()
	}
	return ""
}

func isFreeze(call *ast.Node) bool {
	callee := call.Expression()
	if callee == nil || callee.Kind != ast.KindPropertyAccessExpression {
		return false
	}
	owner := callee.Expression()
	return owner.Kind == ast.KindIdentifier && owner.Text() == "Object" &&
		callee.Name().Text() == "freeze"
}
