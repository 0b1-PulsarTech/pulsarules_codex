package scopes

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/scopebuild"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapScopes

type declarer func(name string, line int)

type scan struct {
	text    string
	lines   tsparse.Lines
	builder scopebuild.Builder
	each    ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.Scope {
	run := &scan{text: text, lines: tsparse.NewLines(text)}
	run.each = func(child *ast.Node) bool {
		run.visit(child)
		return false
	}
	// Module-level names are package state, not a scope a nested name can shadow.
	run.builder.EnterBlind()
	root.AsNode().ForEachChild(run.each)
	return run.builder.Scopes()
}

func (run *scan) visit(node *ast.Node) {
	if node == nil || node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	switch node.Kind {
	case ast.KindFunctionDeclaration:
		run.declare(node.Name())
		run.function(node, run.builder.Declare)
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		run.function(node, run.builder.DeclareLiteralParam)
	case ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor,
		ast.KindSetAccessor:
		run.function(node, run.builder.Declare)
	case ast.KindClassDeclaration:
		run.declare(node.Name())
		node.ForEachChild(run.each)
	case ast.KindBlock, ast.KindCaseBlock, ast.KindModuleBlock, ast.KindForStatement,
		ast.KindForInStatement, ast.KindForOfStatement, ast.KindCatchClause,
		ast.KindClassStaticBlockDeclaration:
		run.scoped(node)
	case ast.KindVariableDeclaration:
		// Unlike in Go, the name is already visible inside its own initializer.
		run.bind(node.Name(), run.builder.Declare)
		run.visit(node.Initializer())
	default:
		node.ForEachChild(run.each)
	}
}

func (run *scan) scoped(node *ast.Node) {
	run.builder.Enter(run.lineOf(node))
	node.ForEachChild(run.each)
	run.builder.Leave()
}

func (run *scan) function(node *ast.Node, param declarer) {
	body := node.Body()
	if body == nil {
		return
	}
	run.builder.Enter(run.lineOf(node))
	for _, parameter := range node.Parameters() {
		run.bind(parameter.Name(), param)
		run.visit(parameter.Initializer())
	}
	run.body(body)
	run.builder.Leave()
}

func (run *scan) body(body *ast.Node) {
	if body.Kind != ast.KindBlock {
		run.visit(body)
		return
	}
	// The body block shares the function's block, as Go's does.
	for _, stmt := range body.Statements() {
		run.visit(stmt)
	}
}

func (run *scan) bind(name *ast.Node, into declarer) {
	if name == nil {
		return
	}
	switch name.Kind {
	case ast.KindIdentifier:
		run.declareInto(name, into)
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		for _, element := range name.Elements() {
			if element.Kind == ast.KindBindingElement {
				run.visit(element.Initializer())
				run.bind(element.Name(), into)
			}
		}
	}
}

func (run *scan) declare(name *ast.Node) {
	run.declareInto(name, run.builder.Declare)
}

func (run *scan) declareInto(name *ast.Node, into declarer) {
	if name == nil || name.Kind != ast.KindIdentifier || name.Text() == "this" {
		return
	}
	into(name.Text(), run.lineOf(name))
}

func (run *scan) lineOf(node *ast.Node) int {
	return run.lines.Of(scanner.SkipTrivia(run.text, node.Pos()))
}
