package settings

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapSettings

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.Setting
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Setting {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	const (
		fieldValue = "value"
		fieldRight = "right"
	)
	switch node.Type(run.lang) {
	case "keyword_argument":
		run.add("", run.field(node, "name"), run.field(node, fieldValue))
	case "pair":
		run.add("", run.field(node, "key"), run.field(node, fieldValue))
	case "assignment":
		run.assignment(run.field(node, "left"), run.field(node, fieldRight))
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) assignment(target, value *ts.Node) {
	if target == nil {
		return
	}
	switch target.Type(run.lang) {
	case "attribute":
		owner := run.field(target, "object").Text(run.source)
		run.add(owner, run.field(target, "attribute"), value)
	case "subscript":
		run.add("", run.field(target, "subscript"), value)
	}
}

func (run *scan) add(owner string, key, value *ts.Node) {
	if key == nil || value == nil {
		return
	}
	name := key.Text(run.source)
	if key.Type(run.lang) != "identifier" {
		text, ok := run.stringText(key)
		if !ok {
			return
		}
		name = text
	}
	if text, ok := run.constantText(value); ok {
		run.found = append(run.found, syntax.Setting{
			Line: int(key.StartPoint().Row) + 1, Key: name, Value: text, Owner: owner,
		})
	}
}

func (run *scan) constantText(value *ts.Node) (string, bool) {
	switch value.Type(run.lang) {
	case "true", "false", "none", "integer", "float":
		return value.Text(run.source), true
	case "attribute":
		return value.Text(run.source), run.field(value, "object").Type(run.lang) == "identifier"
	}
	return run.stringText(value)
}

func (run *scan) stringText(node *ts.Node) (string, bool) {
	if node.Type(run.lang) != "string" {
		return "", false
	}
	text := node.Text(run.source)
	if quote := text[:1]; quote == "'" || quote == "\"" {
		return strings.Trim(text, quote), true
	}
	return "", false
}

func (run *scan) field(node *ts.Node, name string) *ts.Node {
	return node.ChildByFieldName(name, run.lang)
}
