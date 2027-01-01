package twins

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) statements(list []*ast.Node) ([]syntax.Part, bool) {
	parts := make([]syntax.Part, 0, len(list))
	for _, stmt := range list {
		if stmt.Kind != ast.KindExpressionStatement {
			return nil, false
		}
		part := run.expr(stmt.Expression())
		if !isStatement(part) {
			return nil, false
		}
		parts = append(parts, part)
	}
	return parts, true
}

func isStatement(part syntax.Part) bool {
	switch part.Kind {
	case syntax.PartAssign, syntax.PartStep, syntax.PartCall:
		return true
	case syntax.PartWrap:
		return part.Name == "await" && len(part.Parts) == 1 && part.Parts[0].Kind == syntax.PartCall
	}
	return false
}

func (run *scan) exprs(list ...*ast.Node) []syntax.Part {
	parts := make([]syntax.Part, 0, len(list))
	for _, expr := range list {
		parts = append(parts, run.expr(expr))
	}
	return parts
}

func (run *scan) expr(node *ast.Node) syntax.Part {
	if run.isTypeCast(node) {
		written := syntax.OneLine(run.text[node.Pos():node.End()])
		return syntax.Part{Kind: syntax.PartFixed, Text: written}
	}
	node = ast.SkipParentheses(node)
	part := syntax.Part{Kind: leafKind(node.Kind), Text: run.source(node)}
	switch node.Kind {
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression, ast.KindCallExpression:
		return run.access(part, node)
	case ast.KindBinaryExpression, ast.KindPrefixUnaryExpression, ast.KindPostfixUnaryExpression,
		ast.KindTypeOfExpression, ast.KindAwaitExpression:
		return run.operator(part, node)
	}
	return part
}

func leafKind(kind ast.Kind) syntax.PartKind {
	switch kind {
	case ast.KindIdentifier, ast.KindThisKeyword:
		return syntax.PartName
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral, ast.KindNumericLiteral,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return syntax.PartLiteral
	case ast.KindSpreadElement, ast.KindArrowFunction, ast.KindFunctionExpression,
		ast.KindClassExpression, ast.KindYieldExpression:
		return syntax.PartFixed
	case ast.KindConditionalExpression:
		return syntax.PartChoice
	default:
		return syntax.PartOther
	}
}

func (run *scan) access(part syntax.Part, node *ast.Node) syntax.Part {
	const optional = "?."
	var chained *ast.Node
	switch node.Kind {
	case ast.KindPropertyAccessExpression:
		access := node.AsPropertyAccessExpression()
		part.Kind, part.Name = syntax.PartMember, node.Name().Text()
		part.Parts = run.exprs(access.Expression)
		chained = access.QuestionDotToken
		if chained != nil {
			part.Name = optional + part.Name
		}
		return part
	case ast.KindElementAccessExpression:
		access := node.AsElementAccessExpression()
		part.Kind = syntax.PartIndex
		part.Parts = run.exprs(access.Expression, access.ArgumentExpression)
		chained = access.QuestionDotToken
	case ast.KindCallExpression:
		call := node.AsCallExpression()
		part.Kind = syntax.PartCall
		part.Parts = append(run.exprs(call.Expression), run.exprs(call.Arguments.Nodes...)...)
		chained = call.QuestionDotToken
		if call.TypeArguments != nil {
			for _, argument := range call.TypeArguments.Nodes {
				part.Name += "<" + run.source(argument) + ">"
			}
		}
	}
	if chained != nil {
		part.Name += optional
	}
	return part
}

func (run *scan) operator(part syntax.Part, node *ast.Node) syntax.Part {
	switch node.Kind {
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		part.Kind, part.Name = syntax.PartWrap, scanner.TokenToString(binary.OperatorToken.Kind)
		if ast.IsAssignmentOperator(binary.OperatorToken.Kind) {
			part.Kind = syntax.PartAssign
		}
		part.Parts = run.exprs(binary.Left, binary.Right)
	case ast.KindPrefixUnaryExpression:
		unary := node.AsPrefixUnaryExpression()
		return run.unary(part, unary.Operator, unary.Operand)
	case ast.KindPostfixUnaryExpression:
		unary := node.AsPostfixUnaryExpression()
		return run.unary(part, unary.Operator, unary.Operand)
	case ast.KindTypeOfExpression:
		part.Kind, part.Name = syntax.PartWrap, "typeof"
		part.Parts = run.exprs(node.Expression())
	case ast.KindAwaitExpression:
		part.Kind, part.Name = syntax.PartWrap, "await"
		part.Parts = run.exprs(node.Expression())
	}
	return part
}

func (run *scan) isTypeCast(node *ast.Node) bool {
	if node.Kind != ast.KindParenthesizedExpression {
		return false
	}
	start := scanner.SkipTrivia(run.text, node.Pos())
	return strings.Contains(run.text[node.Pos():start], "@type")
}

func (run *scan) unary(part syntax.Part, operator ast.Kind, operand *ast.Node) syntax.Part {
	part.Kind, part.Name = syntax.PartWrap, scanner.TokenToString(operator)
	if operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken {
		part.Kind = syntax.PartStep
	}
	part.Parts = run.exprs(operand)
	return part
}
