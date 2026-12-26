package errortexts

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

type textMatch struct {
	source     string
	conversion bool
}

func (run *scan) sourceOf(
	node *ast.Node, stack textalias.Stack[*ast.Node], at int,
) (textMatch, bool) {
	node = unwrap(node)
	if node == nil {
		return textMatch{}, false
	}
	switch node.Kind {
	case ast.KindIdentifier:
		value, outer, ok := stack.Lookup(node.Text(), at)
		if !ok {
			return textMatch{}, false
		}
		return run.sourceOf(value, outer, value.Pos())
	case ast.KindPropertyAccessExpression:
		if node.Name().Text() != "message" {
			return textMatch{}, false
		}
		source, ok := chainSource(node.Expression())
		return textMatch{source: source}, ok
	case ast.KindCallExpression:
		return run.callSource(node, stack)
	case ast.KindConditionalExpression:
		return run.conditionalSource(node, stack)
	case ast.KindBinaryExpression:
		return run.nullishSource(node, stack)
	}
	return textMatch{}, false
}

func (run *scan) callSource(
	node *ast.Node, stack textalias.Stack[*ast.Node],
) (textMatch, bool) {
	callee := node.Expression()
	args := node.Arguments()
	switch callee.Kind {
	case ast.KindIdentifier:
		if callee.Text() != "String" || len(args) != 1 {
			return textMatch{}, false
		}
		source, ok := chainSource(args[0])
		return textMatch{source: source, conversion: true}, ok
	case ast.KindPropertyAccessExpression:
		name := callee.Name().Text()
		if name == "toString" && len(args) == 0 {
			source, ok := chainSource(callee.Expression())
			return textMatch{source: source, conversion: true}, ok
		}
		if len(args) == 0 && isCaseTrim(name) {
			return run.sourceOf(callee.Expression(), stack, callee.Expression().Pos())
		}
	}
	return textMatch{}, false
}

func (run *scan) conditionalSource(
	node *ast.Node, stack textalias.Stack[*ast.Node],
) (textMatch, bool) {
	expr := node.AsConditionalExpression()
	if blankBranch(expr.WhenTrue) {
		return run.sourceOf(expr.WhenFalse, stack, expr.WhenFalse.Pos())
	}
	thenMatch, ok := run.sourceOf(expr.WhenTrue, stack, expr.WhenTrue.Pos())
	if !ok {
		return textMatch{}, false
	}
	if blankBranch(expr.WhenFalse) {
		return thenMatch, true
	}
	elseMatch, ok := run.sourceOf(expr.WhenFalse, stack, expr.WhenFalse.Pos())
	if !ok || thenMatch.source != elseMatch.source {
		return textMatch{}, false
	}
	return textMatch{
		source:     thenMatch.source,
		conversion: thenMatch.conversion && elseMatch.conversion,
	}, true
}

func blankBranch(node *ast.Node) bool {
	node = unwrap(node)
	if node == nil {
		return false
	}
	if node.Kind == ast.KindNullKeyword ||
		(node.Kind == ast.KindIdentifier && node.Text() == "undefined") {
		return true
	}
	text, ok := plainStringLiteral(node)
	return ok && strings.TrimSpace(text) == ""
}

func (run *scan) nullishSource(
	node *ast.Node, stack textalias.Stack[*ast.Node],
) (textMatch, bool) {
	binary := node.AsBinaryExpression()
	switch binary.OperatorToken.Kind {
	case ast.KindQuestionQuestionToken, ast.KindBarBarToken:
	default:
		return textMatch{}, false
	}
	left, ok := run.sourceOf(binary.Left, stack, binary.Left.Pos())
	if !ok {
		return textMatch{}, false
	}
	if run.blankLiteral(binary.Right) {
		return left, true
	}
	right, ok := run.sourceOf(binary.Right, stack, binary.Right.Pos())
	if !ok || right.source != left.source {
		return textMatch{}, false
	}
	return textMatch{
		source:     left.source,
		conversion: left.conversion || right.conversion,
	}, true
}

func isCaseTrim(name string) bool {
	switch name {
	case "toLowerCase", "toUpperCase", "trim":
		return true
	}
	return false
}

func chainSource(node *ast.Node) (string, bool) {
	parts, ok := chainParts(node)
	if !ok {
		return "", false
	}
	return strings.Join(parts, "."), true
}

func chainParts(node *ast.Node) ([]string, bool) {
	node = unwrap(node)
	if node == nil {
		return nil, false
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return []string{node.Text()}, true
	case ast.KindPropertyAccessExpression:
		base, ok := chainParts(node.Expression())
		if !ok {
			return nil, false
		}
		return append(base, node.Name().Text()), true
	}
	return nil, false
}

func unwrap(node *ast.Node) *ast.Node {
	for node != nil {
		switch node.Kind {
		case ast.KindParenthesizedExpression, ast.KindNonNullExpression:
			node = node.Expression()
		default:
			return node
		}
	}
	return nil
}
