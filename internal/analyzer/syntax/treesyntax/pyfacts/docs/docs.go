package docs

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapDocs

const fieldBody = "body"

type walk struct {
	lang   *ts.Language
	source []byte
	out    []syntax.DocSite
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.DocSite {
	run := &walk{lang: lang, source: source}
	run.module(root)
	run.statements(root, "")
	return run.out
}

func (run *walk) statements(parent *ts.Node, owner string) {
	for idx := range parent.NamedChildCount() {
		run.definition(parent.NamedChild(idx), owner)
	}
}

func (run *walk) definition(node *ts.Node, owner string) {
	const (
		kindFunction  = "function_definition"
		kindClass     = "class_definition"
		kindDecorated = "decorated_definition"
		fieldDef      = "definition"
	)
	switch node.Type(run.lang) {
	case kindDecorated:
		if inner := node.ChildByFieldName(fieldDef, run.lang); inner != nil {
			run.definition(inner, owner)
		}
	case kindFunction:
		run.site(node, owner, run.functionKind(owner, node))
	case kindClass:
		run.site(node, owner, syntax.DocType)
		if body := node.ChildByFieldName(fieldBody, run.lang); body != nil {
			run.statements(body, qualified(owner, run.name(node)))
		}
	}
}

func (run *walk) functionKind(owner string, node *ts.Node) syntax.DocKind {
	const constructor = "__init__"
	switch {
	case owner == "":
		return syntax.DocFunction
	case run.name(node) == constructor:
		return syntax.DocConstructor
	}
	return syntax.DocMethod
}

func (run *walk) site(node *ts.Node, owner string, kind syntax.DocKind) {
	doc := run.docstring(node)
	if doc == nil {
		return
	}
	body, isDoc := unquote(doc.Text(run.source))
	if !isDoc {
		return
	}
	run.out = append(run.out, syntax.DocSite{
		Symbol: qualified(owner, run.name(node)),
		Kind:   kind,
		Line:   int(doc.StartPoint().Row) + 1,
		Exempt: isExempt(body),
	})
}

func (run *walk) name(node *ts.Node) string {
	const fieldName = "name"
	return node.ChildByFieldName(fieldName, run.lang).Text(run.source)
}

func qualified(owner, name string) string {
	if owner == "" {
		return name
	}
	return owner + "." + name
}
