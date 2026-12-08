package typeescapes

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapTypeEscapes

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.TypeEscape
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.TypeEscape {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	switch node.Type(run.lang) {
	case "type":
		run.annotation(node)
		return
	case "call":
		run.cast(node)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) annotation(node *ts.Node) {
	const untyped = "Any"
	kind := node.Type(run.lang)
	named := kind == "identifier" && run.text(node) == untyped
	qualified := kind == "attribute" && strings.HasSuffix(run.text(node), "."+untyped)
	if named || qualified {
		run.add(node, syntax.EscapeUntyped, untyped, "")
		return
	}
	for idx := range node.NamedChildCount() {
		run.annotation(node.NamedChild(idx))
	}
}

func (run *scan) cast(node *ts.Node) {
	const name = "cast"
	callee := run.text(node.ChildByFieldName("function", run.lang))
	if callee != name && !strings.HasSuffix(callee, "."+name) {
		return
	}
	args := node.ChildByFieldName("arguments", run.lang)
	if args == nil || args.NamedChildCount() < 2 {
		return
	}
	run.add(node, syntax.EscapeCast, run.text(args.NamedChild(0)), run.text(args.NamedChild(1)))
}

func (run *scan) add(node *ts.Node, kind syntax.TypeEscapeKind, text, operand string) {
	run.found = append(run.found, syntax.TypeEscape{
		Line: int(node.StartPoint().Row) + 1, Kind: kind, Text: text, Operand: operand,
	})
}

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}
