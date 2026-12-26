package calls

import (
	"strconv"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (run *scan) arg(node *ast.Node) syntax.Arg {
	built := syntax.Arg{Text: run.sourceOf(node), Idents: run.names(node)}
	built.Bool = node.Kind == ast.KindTrueKeyword || node.Kind == ast.KindFalseKeyword
	if node.Kind == ast.KindIdentifier {
		built.Ident = node.Text()
	}
	if node.Kind == ast.KindStringLiteral || node.Kind == ast.KindNoSubstitutionTemplateLiteral {
		built.Str, built.HasStr = node.Text(), true
	}
	built.Lead, built.Trail, built.IsText = textFacts(node)
	built.Interpolated = interpolated(node)
	built.Int, built.HasInt = intLiteral(node)
	if node.Kind == ast.KindNumericLiteral {
		measure := duration.Scalar(language.TypeScript, node.Text())
		built.Millis, built.HasMillis = measure.Millis, measure.HasMillis
	}
	built.Strs = stringElements(node)
	if node.Kind == ast.KindCallExpression && !isConversion(node) {
		built.Inner = []syntax.Call{run.call(node)}
	}
	return built
}

func stringElements(node *ast.Node) []string {
	if node.Kind != ast.KindArrayLiteralExpression {
		return nil
	}
	var found []string
	for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
		if element.Kind == ast.KindStringLiteral ||
			element.Kind == ast.KindNoSubstitutionTemplateLiteral {
			found = append(found, element.Text())
		}
	}
	return found
}

func (run *scan) names(node *ast.Node) []string {
	switch node.Kind {
	case ast.KindIdentifier:
		if _, imported := run.bound[node.Text()]; !imported {
			return []string{node.Text()}
		}
	case ast.KindPropertyAccessExpression:
		return []string{node.Name().Text()}
	case ast.KindParenthesizedExpression, ast.KindNonNullExpression, ast.KindAsExpression,
		ast.KindElementAccessExpression, ast.KindSatisfiesExpression:
		return run.names(node.Expression())
	case ast.KindPrefixUnaryExpression:
		return run.names(node.AsPrefixUnaryExpression().Operand)
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		return append(run.names(binary.Left), run.names(binary.Right)...)
	case ast.KindTemplateExpression:
		return run.templateNames(node)
	case ast.KindCallExpression:
		return run.conversionNames(node)
	}
	return nil
}

func (run *scan) templateNames(node *ast.Node) []string {
	spans := node.AsTemplateExpression().TemplateSpans.Nodes
	names := make([]string, 0, len(spans))
	for _, span := range spans {
		names = append(names, run.names(span.AsTemplateSpan().Expression)...)
	}
	return names
}

func isConversion(call *ast.Node) bool {
	callee := call.Expression()
	return callee.Kind == ast.KindIdentifier && callee.Text() == "String"
}

func (run *scan) conversionNames(call *ast.Node) []string {
	if !isConversion(call) {
		return nil
	}
	var names []string
	for _, arg := range call.Arguments() {
		names = append(names, run.names(arg)...)
	}
	return names
}

func intLiteral(node *ast.Node) (int, bool) {
	const int32Bits = 32
	sign := 1
	node = unparen(node)
	if node.Kind == ast.KindPrefixUnaryExpression {
		unary := node.AsPrefixUnaryExpression()
		switch unary.Operator {
		case ast.KindMinusToken:
			sign = -1
		case ast.KindPlusToken:
		default:
			return 0, false
		}
		node = unparen(unary.Operand)
	}
	if node.Kind != ast.KindNumericLiteral {
		return 0, false
	}
	value, err := strconv.ParseInt(node.Text(), 0, int32Bits)
	if err != nil {
		return 0, false
	}
	return sign * int(value), true
}

func unparen(node *ast.Node) *ast.Node {
	for node.Kind == ast.KindParenthesizedExpression {
		node = node.Expression()
	}
	return node
}
