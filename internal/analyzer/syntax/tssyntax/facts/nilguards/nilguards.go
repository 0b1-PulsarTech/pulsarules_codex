package nilguards

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapNilGuards

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.NilGuard
}

func Collect(root *ast.SourceFile, text string) []syntax.NilGuard {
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
	case ast.KindIfStatement:
		branch := node.AsIfStatement()
		run.guard(node, run.compared(branch.Expression, present), branch.ThenStatement)
		run.guard(node, run.compared(branch.Expression, absent), branch.ElseStatement)
	case ast.KindConditionalExpression:
		choice := node.AsConditionalExpression()
		run.guard(node, run.compared(choice.Condition, present), choice.WhenTrue)
		run.guard(node, run.compared(choice.Condition, absent), choice.WhenFalse)
	case ast.KindBinaryExpression:
		if binary := node.AsBinaryExpression(); isJoin(binary, present) {
			run.guard(node, run.compared(binary.Left, present), binary.Right)
		}
	case ast.KindSourceFile, ast.KindBlock, ast.KindCaseClause, ast.KindDefaultClause:
		run.returnedEarly(node.Statements())
	case ast.KindCallExpression:
		run.optionalCall(node)
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child)
		return false
	})
}

func (run *scan) returnedEarly(list []*ast.Node) {
	for idx, stmt := range list {
		if stmt.Kind != ast.KindIfStatement {
			continue
		}
		branch := stmt.AsIfStatement()
		if branch.ElseStatement != nil || !leavesBare(branch.ThenStatement) {
			continue
		}
		operands := run.compared(branch.Expression, absent)
		for _, next := range list[idx+1:] {
			if run.guard(stmt, operands, next) {
				break
			}
		}
	}
}

func leavesBare(body *ast.Node) bool {
	switch body.Kind {
	case ast.KindBlock:
		list := body.Statements()
		return len(list) == 1 && leavesBare(list[0])
	case ast.KindReturnStatement:
		return body.Expression() == nil
	case ast.KindContinueStatement, ast.KindBreakStatement:
		return true
	}
	return false
}

func (run *scan) guard(node *ast.Node, operands []string, body *ast.Node) bool {
	isFound := false
	for _, operand := range operands {
		if method := run.calledOn(body, operand); method != "" {
			isFound = true
			run.add(node, operand, method)
		}
	}
	return isFound
}

func (run *scan) optionalCall(node *ast.Node) {
	callee := node.Expression()
	if callee.Kind != ast.KindPropertyAccessExpression ||
		callee.AsPropertyAccessExpression().QuestionDotToken == nil {
		return
	}
	run.add(node, run.sourceOf(callee.Expression()), callee.Name().Text())
}

func (run *scan) add(node *ast.Node, operand, method string) {
	run.found = append(run.found, syntax.NilGuard{
		Line: run.line(node), Operand: operand, Method: method,
	})
}

func (run *scan) calledOn(node *ast.Node, operand string) string {
	if node == nil || operand == "" {
		return ""
	}
	if node.Kind == ast.KindCallExpression {
		callee := node.Expression()
		if callee.Kind == ast.KindPropertyAccessExpression &&
			run.sourceOf(callee.Expression()) == operand {
			return callee.Name().Text()
		}
	}
	var method string
	node.ForEachChild(func(child *ast.Node) bool {
		method = run.calledOn(child, operand)
		return method != ""
	})
	return method
}

func (run *scan) sourceOf(node *ast.Node) string {
	start := scanner.SkipTrivia(run.text, node.Pos())
	// The parser gives an empty node for a missing name, and trivia may start past its end.
	if start > node.End() {
		return ""
	}
	return run.text[start:node.End()]
}
