package declarations

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const ConstantCaps = syntax.CapConstants

func Constants(root *ts.Node, lang *ts.Language, source []byte) []syntax.Constant {
	run := &scan{lang: lang, source: source}
	var found []syntax.Constant
	for idx := range root.NamedChildCount() {
		node := run.assignment(root.NamedChild(idx))
		if node == nil {
			continue
		}
		value := node.ChildByFieldName(fieldRight, lang)
		if value == nil || (value.Type(lang) != "integer" && value.Type(lang) != "float") {
			continue
		}
		name := node.ChildByFieldName(fieldLeft, lang).Text(source)
		found = append(found, syntax.Constant{
			Name:     name,
			Value:    value.Text(source),
			Exported: !strings.HasPrefix(name, "_"),
		})
	}
	return found
}
