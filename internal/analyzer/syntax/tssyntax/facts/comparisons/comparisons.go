package comparisons

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapComparisons

type scan struct {
	text  string
	lines tsparse.Lines
	inner map[*ast.Node]bool
	found []syntax.Comparison
	each  ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.Comparison {
	run := &scan{text: text, lines: tsparse.NewLines(text), inner: map[*ast.Node]bool{}}
	run.each = func(child *ast.Node) bool {
		run.walk(child)
		return false
	}
	root.AsNode().ForEachChild(run.each)
	return run.found
}

func (run *scan) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	if op, ok := chainOperator(node); ok && !run.inner[node] {
		run.chain(node, op)
	}
	node.ForEachChild(run.each)
}

func chainOperator(node *ast.Node) (ast.Kind, bool) {
	if node.Kind != ast.KindBinaryExpression {
		return 0, false
	}
	op := node.AsBinaryExpression().OperatorToken.Kind
	return op, op == ast.KindAmpersandAmpersandToken || op == ast.KindBarBarToken
}

func (run *scan) chain(node *ast.Node, op ast.Kind) {
	var operands []syntax.ComparedField
	for _, operand := range run.flatten(node, op) {
		if field, ok := run.comparedField(operand, op); ok {
			operands = append(operands, field)
		}
	}
	if len(operands) == 0 {
		return
	}
	run.found = append(run.found, syntax.Comparison{
		Line:     run.lines.Of(scanner.SkipTrivia(run.text, node.Pos())),
		Op:       operatorText(op),
		Operands: operands,
	})
}

func operatorText(op ast.Kind) string {
	if op == ast.KindBarBarToken {
		return "||"
	}
	return "&&"
}

func (run *scan) flatten(node *ast.Node, op ast.Kind) []*ast.Node {
	node = ast.SkipParentheses(node)
	if got, ok := chainOperator(node); !ok || got != op {
		return []*ast.Node{node}
	}
	run.inner[node] = true
	binary := node.AsBinaryExpression()
	return append(run.flatten(binary.Left, op), run.flatten(binary.Right, op)...)
}
