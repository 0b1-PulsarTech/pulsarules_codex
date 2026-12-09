package typeescapes

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapTypeEscapes

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.TypeEscape
	each  ast.Visitor

	members map[*ast.Node]bool
	guards  []exitGuard
	frames  []scopeFrame
	assigns []assignment
}

func Collect(root *ast.SourceFile, text string) []syntax.TypeEscape {
	run := &scan{
		text: text, lines: tsparse.NewLines(text), members: map[*ast.Node]bool{},
	}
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
	depth, scopes := len(run.guards), len(run.frames)
	run.enter(node)
	switch node.Kind {
	case ast.KindAnyKeyword:
		run.add(node, syntax.EscapeUntyped, "any", "")
	case ast.KindAsExpression:
		run.cast(node, node.AsAsExpression().Type, node.AsAsExpression().Expression)
	case ast.KindTypeAssertionExpression:
		run.cast(node, node.AsTypeAssertion().Type, node.AsTypeAssertion().Expression)
	}
	node.ForEachChild(run.each)
	run.guards, run.frames = run.guards[:depth], run.frames[:scopes]
}

func (run *scan) cast(node, target, operand *ast.Node) {
	if ast.IsConstTypeReference(target) || target.Kind == ast.KindUnknownKeyword {
		return
	}
	run.add(node, syntax.EscapeCast, run.slice(target), run.slice(operand))
	run.found[len(run.found)-1].Guard = run.guardOf(node, run.slice(operand))
}

func (run *scan) add(node *ast.Node, kind syntax.TypeEscapeKind, text, operand string) {
	line := run.lines.Of(scanner.SkipTrivia(run.text, node.Pos()))
	run.found = append(run.found, syntax.TypeEscape{
		Line: line, Kind: kind, Text: text, Operand: operand,
	})
}

func (run *scan) slice(node *ast.Node) string {
	return run.text[scanner.SkipTrivia(run.text, node.Pos()):node.End()]
}
