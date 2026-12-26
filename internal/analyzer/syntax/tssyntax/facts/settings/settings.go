package settings

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapSettings

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.Setting
}

func Collect(root *ast.SourceFile, text string) []syntax.Setting {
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
	case ast.KindPropertyAssignment:
		run.add(node.Name(), node.AsPropertyAssignment().Initializer)
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		if binary.OperatorToken.Kind == ast.KindEqualsToken {
			run.add(memberName(binary.Left), binary.Right)
		}
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child)
		return false
	})
}

func memberName(target *ast.Node) *ast.Node {
	switch target.Kind {
	case ast.KindPropertyAccessExpression:
		return target.Name()
	case ast.KindElementAccessExpression:
		return target.AsElementAccessExpression().ArgumentExpression
	}
	return nil
}

func (run *scan) add(key, value *ast.Node) {
	if key == nil || value == nil {
		return
	}
	if key.Kind != ast.KindIdentifier && key.Kind != ast.KindStringLiteral {
		return
	}
	if text, ok := run.constantText(value); ok {
		run.found = append(run.found, syntax.Setting{
			Line: run.line(key), Key: key.Text(), Value: text,
		})
	}
}

func (run *scan) constantText(value *ast.Node) (string, bool) {
	switch value.Kind {
	case ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return run.sourceOf(value), true
	case ast.KindNumericLiteral, ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return value.Text(), true
	case ast.KindIdentifier:
		return value.Text(), value.Text() == "undefined"
	case ast.KindPropertyAccessExpression:
		return run.sourceOf(value), value.Expression().Kind == ast.KindIdentifier
	case ast.KindArrowFunction, ast.KindFunctionExpression:
		return run.answer(value.Body())
	}
	return "", false
}

func (run *scan) answer(body *ast.Node) (string, bool) {
	if body == nil {
		return "", false
	}
	if body.Kind == ast.KindBlock {
		statements := body.Statements()
		if len(statements) == 0 {
			return "() undefined", true
		}
		returned := statements[0]
		if returned.Kind != ast.KindReturnStatement || returned.Expression() == nil {
			return "", false
		}
		body = returned.Expression()
	}
	if body.Kind == ast.KindArrowFunction || body.Kind == ast.KindFunctionExpression {
		return "", false
	}
	text, ok := run.constantText(body)
	return "() " + text, ok
}

func (run *scan) sourceOf(node *ast.Node) string {
	return run.text[scanner.SkipTrivia(run.text, node.Pos()):node.End()]
}
