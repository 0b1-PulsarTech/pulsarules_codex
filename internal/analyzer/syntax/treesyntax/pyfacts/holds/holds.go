package holds

import (
	"cmp"
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/holdstate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/calls"
)

const Caps = syntax.CapHolds

const (
	kindCall       = "call"
	kindIdent      = "identifier"
	kindAssignment = "assignment"
	kindParen      = "parenthesized_expression"
	fieldLeft      = "left"
	fieldRight     = "right"
)

type scopeKind string

const (
	scopeFunction scopeKind = "function"
	scopeOther    scopeKind = "other"
)

type frame struct {
	kind   scopeKind
	locals map[string]*holdstate.State
	opened []syntax.Hold
}

type scan struct {
	lang   *ts.Language
	source []byte
	callee func(*ts.Node) syntax.Call
	frames []*frame
	stack  []*ts.Node
	found  []syntax.Hold
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Hold {
	run := &scan{lang: lang, source: source, callee: calls.NewCallee(root, lang, source)}
	run.scoped(root, scopeOther)
	slices.SortStableFunc(run.found, func(left, right syntax.Hold) int {
		return cmp.Compare(left.Line, right.Line)
	})
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	if node.IsError() || node.IsMissing() {
		return
	}
	switch node.Type(run.lang) {
	case "function_definition":
		run.scoped(node, scopeFunction)
		return
	case "lambda", "class_definition", "generator_expression", "list_comprehension",
		"set_comprehension", "dictionary_comprehension":
		run.scoped(node, scopeOther)
		return
	case kindAssignment:
		run.bind(node)
	case kindIdent:
		run.use(node)
	}
	run.children(node)
}

func (run *scan) children(node *ts.Node) {
	run.stack = append(run.stack, node)
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
	run.stack = run.stack[:len(run.stack)-1]
}

func (run *scan) scoped(node *ts.Node, kind scopeKind) {
	current := &frame{kind: kind, locals: map[string]*holdstate.State{}}
	run.frames = append(run.frames, current)
	run.children(node)
	run.frames = run.frames[:len(run.frames)-1]
	for _, opened := range current.opened {
		hold, isKept := holdstate.Of(current.locals, opened.Handle).Fill(opened)
		if isKept {
			run.found = append(run.found, hold)
		}
	}
}

func (run *scan) bind(node *ts.Node) {
	current := run.frames[len(run.frames)-1]
	left := node.ChildByFieldName(fieldLeft, run.lang)
	value := node.ChildByFieldName(fieldRight, run.lang)
	for value != nil && (value.Type(run.lang) == kindParen || value.Type(run.lang) == "await") {
		value = value.NamedChild(0)
	}
	if current.kind != scopeFunction || left == nil || left.Type(run.lang) != kindIdent ||
		value == nil || value.Type(run.lang) != kindCall {
		return
	}
	// The outer target of a chained assignment keeps the value too.
	if run.stack[len(run.stack)-1].Type(run.lang) == kindAssignment {
		holdstate.Of(current.locals, left.Text(run.source)).Drop()
		return
	}
	hold := run.callee(value)
	current.opened = append(current.opened, syntax.Hold{
		Line: int(value.StartPoint().Row) + 1, Handle: left.Text(run.source),
		Package: hold.Package, Name: hold.Name, Receiver: hold.Receiver, Via: hold.Via,
	})
}
