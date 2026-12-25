package bindings

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const kindAttribute = "attribute"

type scan struct {
	lang    *ts.Language
	source  []byte
	seen    map[syntax.Binding]bool
	sources map[string]string
	found   []syntax.Binding
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Binding {
	run := &scan{
		lang: lang, source: source,
		seen: map[syntax.Binding]bool{}, sources: map[string]string{},
	}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	switch node.Type(run.lang) {
	case "assignment", "augmented_assignment", "for_statement", "for_in_clause":
		run.targets(node.ChildByFieldName("left", run.lang), false)
	case "named_expression":
		run.targets(node.ChildByFieldName("name", run.lang), false)
	case "as_pattern_target", "delete_statement", "case_pattern":
		run.children(node, false)
	case "except_clause":
		run.targets(node.ChildByFieldName("alias", run.lang), false)
	case "class_definition":
		run.classBody(node)
	case "function_definition":
		run.define(node)
	case "import_statement", "import_from_statement":
		run.imports(node)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) targets(node *ts.Node, member bool) {
	if node == nil {
		return
	}
	switch node.Type(run.lang) {
	case "identifier":
		run.add(syntax.Binding{Name: node.Text(run.source), Member: member})
	case kindAttribute:
		run.attribute(node)
	case "subscript", "call":
	default:
		run.children(node, member)
	}
}

func (run *scan) children(node *ts.Node, member bool) {
	for idx := range node.NamedChildCount() {
		run.targets(node.NamedChild(idx), member)
	}
}

func (run *scan) attribute(node *ts.Node) {
	object := node.ChildByFieldName("object", run.lang)
	if object == nil {
		return
	}
	if owner := object.Text(run.source); owner == "self" || owner == "cls" {
		run.targets(node.ChildByFieldName(kindAttribute, run.lang), true)
	}
}

func (run *scan) classBody(class *ts.Node) {
	body := class.ChildByFieldName("body", run.lang)
	if body == nil {
		return
	}
	// A class decorator may replace any method.
	isDecorated := class.Parent() != nil && class.Parent().Type(run.lang) == "decorated_definition"
	for idx := range body.NamedChildCount() {
		statement := body.NamedChild(idx)
		if isDecorated {
			run.replaceable(statement)
		}
		if statement.Type(run.lang) == "expression_statement" {
			statement = statement.NamedChild(0)
		}
		if statement != nil && statement.Type(run.lang) == "assignment" {
			run.targets(statement.ChildByFieldName("left", run.lang), true)
		}
	}
}

func (run *scan) replaceable(statement *ts.Node) {
	if statement.Type(run.lang) == "decorated_definition" {
		statement = statement.ChildByFieldName("definition", run.lang)
	}
	if statement != nil && statement.Type(run.lang) == "function_definition" {
		run.targets(statement.ChildByFieldName("name", run.lang), true)
	}
}

func (run *scan) define(node *ts.Node) {
	owner := node.Parent()
	if owner != nil && owner.Type(run.lang) == "decorated_definition" {
		owner = owner.Parent()
	}
	if owner != nil && owner.Type(run.lang) == "block" {
		owner = owner.Parent()
	}
	name := node.ChildByFieldName("name", run.lang)
	if name != nil && (owner == nil || owner.Type(run.lang) != "class_definition") {
		run.origin(name.Text(run.source), "def")
	}
}

func (run *scan) origin(local, origin string) {
	if previous, isBound := run.sources[local]; isBound && previous != origin {
		run.add(syntax.Binding{Name: local})
	}
	run.sources[local] = origin
}

func (run *scan) add(built syntax.Binding) {
	if !run.seen[built] {
		run.seen[built] = true
		run.found = append(run.found, built)
	}
}
