package errortexts

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapErrorTexts

type assignment struct {
	count int
	rhs   *ts.Node
}

type scope struct {
	assignments map[string]*assignment
}

type scan struct {
	lang      *ts.Language
	source    []byte
	constants map[string]string
	facts     []syntax.ErrorText
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.ErrorText {
	run := &scan{lang: lang, source: source, constants: constantsOf(root, lang, source)}
	run.walk(root, nil, nil)
	return run.facts
}

func (run *scan) walk(node *ts.Node, stack []*scope, catches []string) {
	if node == nil || node.IsError() || node.IsMissing() {
		return
	}
	kind := node.Type(run.lang)
	switch kind {
	case kindFunction, kindLambda:
		body := node.ChildByFieldName("body", run.lang)
		stack = append(slices.Clone(stack), run.scopeOf(body))
	case "except_clause":
		if alias := catchAlias(node, run); alias != "" {
			catches = append(slices.Clone(catches), alias)
		}
	}
	run.check(node, stack, catches)
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx), stack, catches)
	}
}

func catchAlias(node *ts.Node, run *scan) string {
	alias := node.ChildByFieldName("alias", run.lang)
	if alias != nil && alias.Type(run.lang) == kindIdentifier {
		return run.text(alias)
	}
	named := node.NamedChild(0)
	if named == nil {
		return ""
	}
	if named.Type(run.lang) == "as_pattern" && named.NamedChildCount() > 0 {
		target := named.NamedChild(named.NamedChildCount() - 1)
		if target.Type(run.lang) == "as_pattern_target" && target.NamedChildCount() > 0 {
			target = target.NamedChild(target.NamedChildCount() - 1)
		}
		if target.Type(run.lang) == kindIdentifier {
			return run.text(target)
		}
	}
	return ""
}

func (run *scan) scopeOf(body *ts.Node) *scope {
	found := &scope{assignments: map[string]*assignment{}}
	if body != nil {
		run.collectAssignments(body, found)
	}
	return found
}

func (run *scan) collectAssignments(node *ts.Node, found *scope) {
	if node == nil {
		return
	}
	kind := node.Type(run.lang)
	if kind == kindFunction || kind == kindLambda {
		return
	}
	switch kind {
	case kindAssignment:
		run.recordTarget(
			node.ChildByFieldName("left", run.lang),
			node.ChildByFieldName("right", run.lang),
			found,
		)
	case "augmented_assignment":
		run.recordTarget(node.ChildByFieldName("left", run.lang), nil, found)
	case "named_expression":
		run.recordTarget(
			node.ChildByFieldName("name", run.lang),
			node.ChildByFieldName("value", run.lang),
			found,
		)
	}
	for idx := range node.NamedChildCount() {
		run.collectAssignments(node.NamedChild(idx), found)
	}
}

func (run *scan) recordTarget(target, rhs *ts.Node, found *scope) {
	if target == nil || target.Type(run.lang) != kindIdentifier {
		return
	}
	name := run.text(target)
	item := found.assignments[name]
	if item == nil {
		item = &assignment{}
		found.assignments[name] = item
	}
	item.count++
	if item.count > 1 {
		item.rhs = nil
		return
	}
	item.rhs = rhs
}

func (run *scan) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}
