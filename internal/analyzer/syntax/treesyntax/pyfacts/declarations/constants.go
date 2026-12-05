package declarations

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ConstantCaps = syntax.CapConstants

func Constants(root *ts.Node, lang *ts.Language, source []byte) []syntax.Constant {
	run := &scan{lang: lang, source: source}
	var found []syntax.Constant
	for _, node := range run.assigned(root) {
		if item, ok := run.constant(node); ok {
			found = append(found, item)
		}
	}
	return found
}

func (run *scan) constant(node *ts.Node) (syntax.Constant, bool) {
	value := node.ChildByFieldName(fieldRight, run.lang)
	if value == nil {
		return syntax.Constant{}, false
	}
	name := node.ChildByFieldName(fieldLeft, run.lang).Text(run.source)
	item := syntax.Constant{
		Name:     name,
		Value:    value.Text(run.source),
		Exported: !run.isPrivate(name),
	}
	switch value.Type(run.lang) {
	case "integer", "float":
		measure := duration.Scalar(language.Python, item.Value)
		item.Millis, item.HasMillis = measure.Millis, measure.HasMillis
	case kindIdentifier:
		item.Alias = item.Value
	default:
		return syntax.Constant{}, false
	}
	return item, true
}
