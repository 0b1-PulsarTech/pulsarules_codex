package twins

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapTwins

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.Twin
	each  ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.Twin {
	run := &scan{text: text, lines: tsparse.NewLines(text)}
	run.each = func(child *ast.Node) bool {
		run.walk(child)
		return false
	}
	root.AsNode().ForEachChild(run.each)
	return run.found
}

func (run *scan) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if isReparsed(node) {
		return
	}
	if node.Kind == ast.KindIfStatement && !isElseIf(node) {
		if twin, ok := run.twin(node.AsIfStatement()); ok {
			twin.Line = run.lines.Of(scanner.SkipTrivia(run.text, node.Pos()))
			run.found = append(run.found, twin)
		}
	}
	node.ForEachChild(run.each)
}

func isElseIf(node *ast.Node) bool {
	parent := node.Parent
	return parent != nil && parent.Kind == ast.KindIfStatement &&
		parent.AsIfStatement().ElseStatement == node
}

func (run *scan) twin(branch *ast.IfStatement) (syntax.Twin, bool) {
	if branch.ElseStatement == nil {
		return syntax.Twin{}, false
	}
	const maxStatements = 3
	then, other := bodyOf(branch.ThenStatement), bodyOf(branch.ElseStatement)
	if len(then) != len(other) || len(then) == 0 || len(then) > maxStatements {
		return syntax.Twin{}, false
	}
	thenParts, ok := run.statements(then)
	if !ok {
		return syntax.Twin{}, false
	}
	elseParts, ok := run.statements(other)
	if !ok {
		return syntax.Twin{}, false
	}
	return syntax.Twin{
		// The else statement's position starts right after the else keyword.
		ElseLine:  run.lines.Of(branch.ElseStatement.Pos() - 1),
		Condition: run.expr(branch.Expression),
		Then:      thenParts,
		Else:      elseParts,
	}, true
}

func bodyOf(node *ast.Node) []*ast.Node {
	if node.Kind != ast.KindBlock {
		return []*ast.Node{node}
	}
	// The parser also puts its cloned CommonJS export nodes inside a block.
	return slices.DeleteFunc(slices.Clone(node.Statements()), isReparsed)
}

func isReparsed(node *ast.Node) bool { return node.Flags&ast.NodeFlagsReparsed != 0 }

func (run *scan) source(node *ast.Node) string {
	start := scanner.SkipTrivia(run.text, node.Pos())
	return syntax.OneLine(run.text[start:node.End()])
}
