package signatures

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) paramTypes(fn *ts.Node) []syntax.ParamType {
	params := fn.ChildByFieldName("parameters", run.lang)
	if params == nil {
		return nil
	}
	var found []syntax.ParamType
	for idx := range params.NamedChildCount() {
		param := params.NamedChild(idx)
		switch param.Type(run.lang) {
		case "comment", "keyword_separator", "positional_separator":
			continue
		}
		found = append(found, syntax.ParamType{
			Name:     run.paramName(param),
			Type:     run.typeText(param, "type"),
			Optional: param.ChildByFieldName("value", run.lang) != nil,
		})
	}
	return found
}

func (run *scan) paramName(param *ts.Node) string {
	if name := param.ChildByFieldName("name", run.lang); name != nil {
		return name.Text(run.source)
	}
	if param.Type(run.lang) == "typed_parameter" && param.NamedChildCount() > 0 {
		return param.NamedChild(0).Text(run.source)
	}
	return param.Text(run.source)
}

func (run *scan) typeText(node *ts.Node, field string) string {
	declared := node.ChildByFieldName(field, run.lang)
	if declared == nil {
		return ""
	}
	return declared.Text(run.source)
}
