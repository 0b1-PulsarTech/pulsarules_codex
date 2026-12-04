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

type Facts struct {
	Imports []syntax.Import
	Groups  []string
}

type walk struct {
	lang   *ts.Language
	source []byte
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) Facts {
	run := walk{lang: lang, source: source}
	found := make([]syntax.Import, 0, root.NamedChildCount())
	for idx := range root.NamedChildCount() {
		found = append(found, run.statement(root.NamedChild(idx))...)
	}
	if len(found) == 0 {
		return Facts{}
	}
	return Facts{Imports: found, Groups: []string{"stdlib", "third-party", "local"}}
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
		return []syntax.Import{run.entry(module, node)}
	case kindFuture:
		return []syntax.Import{run.entry("__future__", node)}
	}
	return nil
}

func (run walk) plain(node *ts.Node) []syntax.Import {
	const (
		kindAliased = "aliased_import"
		fieldName   = "name"
	)
	found := make([]syntax.Import, 0, node.NamedChildCount())
	for idx := range node.NamedChildCount() {
		name := node.NamedChild(idx)
		if name.Type(run.lang) == kindAliased {
			name = name.ChildByFieldName(fieldName, run.lang)
		}
		found = append(found, run.entry(run.text(name), node))
	}
	return found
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
