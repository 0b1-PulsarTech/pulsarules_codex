package holds

import (
	"cmp"
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/holdstate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapHolds

type scopeKind string

const (
	scopeFunction scopeKind = "function"
	scopeOther    scopeKind = "other"
)

type frame struct {
	kind     scopeKind
	locals   map[string]*holdstate.State
	declared map[string]bool
	opened   []syntax.Hold
}

type scan struct {
	text   string
	lines  tsparse.Lines
	callee func(*ast.Node) syntax.Call
	frames []*frame
	found  []syntax.Hold
	each   ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.Hold {
	run := &scan{text: text, lines: tsparse.NewLines(text), callee: calls.NewCallee(root)}
	run.each = func(child *ast.Node) bool {
		run.walk(child)
		return false
	}
	run.scoped(root.AsNode(), scopeOther)
	slices.SortStableFunc(run.found, func(left, right syntax.Hold) int {
		return cmp.Compare(left.Line, right.Line)
	})
	return run.found
}

func (run *scan) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 && node.Kind != ast.KindAsExpression {
		return
	}
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		run.scoped(node, scopeFunction)
		return
	case ast.KindClassDeclaration, ast.KindClassExpression:
		run.scoped(node, scopeOther)
		return
	case ast.KindVariableDeclaration:
		run.declare(node)
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		if binary.OperatorToken.Kind == ast.KindEqualsToken {
			run.assign(node, binary)
		}
	case ast.KindIdentifier:
		run.use(node)
	}
	node.ForEachChild(run.each)
}

func (run *scan) scoped(node *ast.Node, kind scopeKind) {
	current := &frame{
		kind: kind, locals: map[string]*holdstate.State{}, declared: map[string]bool{},
	}
	run.frames = append(run.frames, current)
	node.ForEachChild(run.each)
	run.frames = run.frames[:len(run.frames)-1]
	for _, opened := range current.opened {
		hold, isKept := holdstate.Of(current.locals, opened.Handle).Fill(opened)
		// A parameter and a name of an outer function are not declared here.
		if isKept && current.declared[opened.Handle] {
			run.found = append(run.found, hold)
		}
	}
}

func (run *scan) declare(node *ast.Node) {
	name := node.Name()
	if name == nil || name.Kind != ast.KindIdentifier {
		return
	}
	run.frames[len(run.frames)-1].declared[name.Text()] = true
	// A using declaration releases the value itself; await using sets the same bit.
	list := node.Parent
	if list.Flags&ast.NodeFlagsUsing != 0 {
		return
	}
	run.bind(name, node.Initializer())
}

func (run *scan) assign(node *ast.Node, binary *ast.BinaryExpression) {
	if node.Parent.Kind == ast.KindExpressionStatement {
		run.bind(binary.Left, binary.Right)
		return
	}
	// An assignment used as a value hands the handle to whatever reads it.
	if binary.Left.Kind == ast.KindIdentifier {
		holdstate.Of(run.frames[len(run.frames)-1].locals, binary.Left.Text()).Drop()
	}
}

func (run *scan) bind(name, value *ast.Node) {
	current := run.frames[len(run.frames)-1]
	for value != nil && isWrapper(value.Kind) {
		value = value.Expression()
	}
	if current.kind != scopeFunction || name.Kind != ast.KindIdentifier ||
		value == nil || value.Kind != ast.KindCallExpression {
		return
	}
	named := run.callee(value)
	current.opened = append(current.opened, syntax.Hold{
		Line:   run.lines.Of(scanner.SkipTrivia(run.text, value.Pos())),
		Handle: name.Text(), Package: named.Package, Name: named.Name,
		Receiver: named.Receiver, Via: named.Via,
	})
}

func isWrapper(kind ast.Kind) bool {
	switch kind {
	case ast.KindParenthesizedExpression, ast.KindAwaitExpression, ast.KindAsExpression,
		ast.KindSatisfiesExpression, ast.KindTypeAssertionExpression, ast.KindNonNullExpression:
		return true
	}
	return false
}
