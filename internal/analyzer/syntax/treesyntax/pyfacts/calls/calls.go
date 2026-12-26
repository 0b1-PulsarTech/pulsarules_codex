package calls

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapCalls | syntax.CapRefs | syntax.CapFields

const (
	kindCall      = "call"
	kindAttribute = "attribute"
	kindIdent     = "identifier"
	fieldFunction = "function"
	fieldObject   = "object"
	fieldAttr     = "attribute"
	fieldArgs     = "arguments"
)

type Facts struct {
	Calls   []syntax.Call
	Refs    []syntax.Ref
	Fields  []syntax.Field
	Escapes []syntax.Escape
}

type scan struct {
	lang   *ts.Language
	source []byte
	bound  map[string]binding
	facts  Facts
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) Facts {
	run := &scan{lang: lang, source: source, bound: map[string]binding{}}
	run.bind(root)
	run.walk(root)
	return run.facts
}

func (run *scan) walk(node *ts.Node) {
	if node.IsError() || node.IsMissing() {
		return
	}
	if node.Type(run.lang) == kindCall {
		run.facts.Calls = append(run.facts.Calls, run.call(node))
	}
	run.producedRefs(node)
	run.escapes(node)
	run.field(node)
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) call(node *ts.Node) syntax.Call {
	built := syntax.Call{
		Line:    run.line(node),
		EndLine: run.endLine(node),
		Assign:  run.assignTarget(node),
		Member:  run.memberTarget(node),
		Targets: run.targets(node),

		IsStatement: run.isStatement(node),
		IsDaemon:    run.isDaemon(node),
		IsReturned:  run.isReturned(node),
	}
	if fun := node.ChildByFieldName(fieldFunction, run.lang); fun != nil {
		built.Package, built.Name, built.Receiver = run.callee(fun)
		if built.Name == "" {
			built.Via = run.pathOf(fun)
		}
		if built.Package != "" {
			chain, _ := run.chain(fun)
			built.Local = chain[0]
		}
	}
	if args := node.ChildByFieldName(fieldArgs, run.lang); args != nil {
		built.Args = run.args(args)
		built.Keys = run.keys(args)
	}
	return built
}

func (run *scan) callee(fun *ts.Node) (pkg, name, receiver string) {
	chain, ok := run.chain(fun)
	if !ok {
		return "", "", ""
	}
	if fun.Type(run.lang) == kindAttribute {
		receiver = run.text(fun.ChildByFieldName(fieldObject, run.lang))
	}
	if pkg, name, ok = run.resolve(chain); ok {
		return pkg, name, receiver
	}
	return "", chain[len(chain)-1], receiver
}

func (run *scan) chain(node *ts.Node) ([]string, bool) {
	if node == nil {
		return nil, false
	}
	switch node.Type(run.lang) {
	case kindIdent:
		return []string{run.text(node)}, true
	case kindAttribute:
		base, ok := run.chain(node.ChildByFieldName(fieldObject, run.lang))
		if !ok {
			return nil, false
		}
		return append(base, run.text(node.ChildByFieldName(fieldAttr, run.lang))), true
	}
	return nil, false
}

func (run *scan) pathOf(node *ts.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type(run.lang) {
	case kindIdent:
		return run.text(node)
	case kindCall:
		return run.pathOf(node.ChildByFieldName(fieldFunction, run.lang))
	case kindAttribute:
		base := run.pathOf(node.ChildByFieldName(fieldObject, run.lang))
		if base != "" {
			return base + "." + run.text(node.ChildByFieldName(fieldAttr, run.lang))
		}
	}
	return ""
}

func (run *scan) resolve(chain []string) (pkg, name string, ok bool) {
	bound, found := run.bound[chain[0]]
	if !found {
		return "", "", false
	}
	rest := chain[1:]
	if bound.member != "" {
		return bound.module, strings.Join(append([]string{bound.member}, rest...), "."), true
	}
	if len(rest) == 0 {
		return "", "", false
	}
	middle := strings.Join(append([]string{bound.module}, rest[:len(rest)-1]...), ".")
	return middle, rest[len(rest)-1], true
}

func (run *scan) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) endLine(node *ts.Node) int {
	end := node.EndPoint()
	row := int(end.Row) + 1
	if end.Column == 0 && row > run.line(node) {
		row--
	}
	return row
}

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}
