package selfpairs

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/namechain"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapSelfPairs

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.SelfPair
	each  ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.SelfPair {
	run := &scan{text: text, lines: tsparse.NewLines(text)}
	run.each = func(child *ast.Node) bool {
		run.walk(child)
		return false
	}
	root.AsNode().ForEachChild(run.each)
	return run.found
}

func (run *scan) walk(node *ast.Node) {
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	if node.Kind == ast.KindBinaryExpression {
		run.binary(node)
	}
	node.ForEachChild(run.each)
}

func (run *scan) binary(node *ast.Node) {
	binary := node.AsBinaryExpression()
	op, ok := operatorText(binary.OperatorToken.Kind)
	if !ok {
		return
	}
	if op == "=" && (node.Parent == nil || node.Parent.Kind != ast.KindExpressionStatement) {
		return
	}
	if op == "=" && run.isTypeCast(binary.Right) {
		return
	}
	left, ok := namechain.Of(ast.SkipParentheses(binary.Left))
	if !ok {
		return
	}
	right, ok := namechain.Of(ast.SkipParentheses(binary.Right))
	if !ok || !slices.Equal(left, right) {
		return
	}
	run.found = append(run.found, syntax.SelfPair{
		Line:  run.lines.Of(scanner.SkipTrivia(run.text, node.Pos())),
		Op:    op,
		Text:  strings.Join(left, "."),
		Plain: len(left) == 1 && left[0] != "this",
	})
}

func (run *scan) isTypeCast(node *ast.Node) bool {
	if node.Kind != ast.KindParenthesizedExpression {
		return false
	}
	start := scanner.SkipTrivia(run.text, node.Pos())
	return strings.Contains(run.text[node.Pos():start], "@type")
}

func operatorText(kind ast.Kind) (string, bool) {
	switch kind {
	case ast.KindEqualsToken:
		return "=", true
	case ast.KindEqualsEqualsToken:
		return "==", true
	case ast.KindExclamationEqualsToken:
		return "!=", true
	case ast.KindEqualsEqualsEqualsToken:
		return "===", true
	case ast.KindExclamationEqualsEqualsToken:
		return "!==", true
	case ast.KindLessThanToken:
		return "<", true
	case ast.KindLessThanEqualsToken:
		return "<=", true
	case ast.KindGreaterThanToken:
		return ">", true
	case ast.KindGreaterThanEqualsToken:
		return ">=", true
	}
	return "", false
}
