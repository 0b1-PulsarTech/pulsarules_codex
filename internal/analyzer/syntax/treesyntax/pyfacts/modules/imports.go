package modules

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapImports

const (
	GroupStdlib = iota
	GroupThirdParty
	GroupLocal
)

const (
	kindAliased = "aliased_import"
	fieldName   = "name"
	fieldAlias  = "alias"
)

type Facts struct {
	Imports []syntax.Import
	Nested  []syntax.Import
	Groups  []string
}

type walk struct {
	lang   *ts.Language
	source []byte
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) Facts {
	run := walk{lang: lang, source: source}
	found := make([]syntax.Import, 0, root.NamedChildCount())
	var nested []syntax.Import
	for idx := range root.NamedChildCount() {
		child := root.NamedChild(idx)
		direct := run.statement(child)
		found = append(found, direct...)
		if len(direct) == 0 {
			nested = run.nested(child, nested)
		}
	}
	if len(found) == 0 {
		return Facts{Nested: nested}
	}
	return Facts{
		Imports: found, Nested: nested, Groups: []string{"stdlib", "third-party", "local"},
	}
}

func (run walk) nested(node *ts.Node, found []syntax.Import) []syntax.Import {
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if direct := run.statement(child); len(direct) > 0 {
			found = append(found, direct...)
			continue
		}
		found = run.nested(child, found)
	}
	return found
}

func (run walk) statement(node *ts.Node) []syntax.Import {
	const (
		kindImport  = "import_statement"
		kindFrom    = "import_from_statement"
		kindFuture  = "future_import_statement"
		fieldModule = "module_name"
	)
	switch node.Type(run.lang) {
	case kindImport:
		return run.plain(node)
	case kindFrom:
		module := run.text(node.ChildByFieldName(fieldModule, run.lang))
		found := run.entry(module, node)
		found.Binds = run.fromBinds(node)
		return []syntax.Import{found}
	case kindFuture:
		return []syntax.Import{run.entry("__future__", node)}
	}
	return nil
}

func (run walk) plain(node *ts.Node) []syntax.Import {
	found := make([]syntax.Import, 0, node.NamedChildCount())
	for idx := range node.NamedChildCount() {
		name := node.NamedChild(idx)
		alias := run.text(name.ChildByFieldName(fieldAlias, run.lang))
		if name.Type(run.lang) == kindAliased {
			name = name.ChildByFieldName(fieldName, run.lang)
		}
		module := run.text(name)
		entry := run.entry(module, node)
		if root, _, _ := strings.Cut(module, "."); alias == "" {
			entry.Binds = root + "="
		} else {
			entry.Binds = alias + "=*"
		}
		found = append(found, entry)
	}
	return found
}

func (run walk) fromBinds(node *ts.Node) string {
	const kindName = "dotted_name"
	var pairs []string
	// The first named child is the module itself.
	for idx := 1; idx < node.NamedChildCount(); idx++ {
		name := node.NamedChild(idx)
		switch name.Type(run.lang) {
		case kindName:
			pairs = append(pairs, run.text(name)+"="+run.text(name))
		case kindAliased:
			origin := run.text(name.ChildByFieldName(fieldName, run.lang))
			pairs = append(pairs, run.text(name.ChildByFieldName(fieldAlias, run.lang))+"="+origin)
		}
	}
	return strings.Join(pairs, " ")
}

func (run walk) entry(module string, node *ts.Node) syntax.Import {
	return syntax.Import{
		Literal: module,
		Line:    int(node.StartPoint().Row) + 1,
		Group:   group(module),
	}
}

func group(module string) int {
	top, _, _ := strings.Cut(module, ".")
	switch {
	case strings.HasPrefix(module, "."):
		return GroupLocal
	case isStdlib(top):
		return GroupStdlib
	}
	return GroupThirdParty
}

func (run walk) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}
