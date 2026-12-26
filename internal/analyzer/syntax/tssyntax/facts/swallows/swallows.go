package swallows

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapSwallows

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.Swallow
}

func Collect(root *ast.SourceFile, text string) []syntax.Swallow {
	run := &scan{text: text, lines: tsparse.NewLines(text)}
	run.walk(root.AsNode())
	return run.found
}

func (run *scan) line(node *ast.Node) int {
	return run.lines.Of(scanner.SkipTrivia(run.text, node.Pos()))
}

func (run *scan) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	switch node.Kind {
	case ast.KindCatchClause:
		run.add(node, node.AsCatchClause().Block)
	case ast.KindCallExpression:
		run.rejection(node)
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child)
		return false
	})
}

func (run *scan) rejection(node *ast.Node) {
	const catchMethod = "catch"
	callee, args := node.Expression(), node.Arguments()
	if callee.Kind != ast.KindPropertyAccessExpression || callee.Name().Text() != catchMethod ||
		len(args) != 1 {
		return
	}
	if handler := args[0]; handler.Kind == ast.KindArrowFunction ||
		handler.Kind == ast.KindFunctionExpression {
		run.add(handler, handler.Body())
	}
}

func (run *scan) add(node, body *ast.Node) {
	kind, ok := swallows(body)
	if !ok {
		return
	}
	run.found = append(run.found, syntax.Swallow{
		Line: run.line(node), EndLine: run.lines.Of(node.End() - 1), Kind: kind,
	})
}

func swallows(body *ast.Node) (syntax.SwallowKind, bool) {
	if body.Kind != ast.KindBlock {
		return kindOf(body), isDefault(body)
	}
	kind := syntax.SwallowEmpty
	for _, statement := range body.Statements() {
		switch statement.Kind {
		case ast.KindEmptyStatement, ast.KindContinueStatement:
		case ast.KindReturnStatement:
			value := statement.Expression()
			if value == nil {
				continue
			}
			if !isDefault(value) {
				return "", false
			}
			kind = kindOf(value)
		default:
			return "", false
		}
	}
	return kind, true
}

func kindOf(value *ast.Node) syntax.SwallowKind {
	if isUndefined(value) {
		return syntax.SwallowEmpty
	}
	return syntax.SwallowDefault
}

func isUndefined(value *ast.Node) bool {
	return value.Kind == ast.KindIdentifier && value.Text() == "undefined"
}

func isDefault(value *ast.Node) bool {
	switch value.Kind {
	case ast.KindNullKeyword, ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNumericLiteral:
		return true
	case ast.KindIdentifier:
		return isUndefined(value)
	case ast.KindStringLiteral:
		return value.Text() == ""
	case ast.KindArrayLiteralExpression:
		return len(value.AsArrayLiteralExpression().Elements.Nodes) == 0
	case ast.KindObjectLiteralExpression:
		return len(value.AsObjectLiteralExpression().Properties.Nodes) == 0
	case ast.KindParenthesizedExpression:
		return isDefault(value.Expression())
	}
	return false
}
