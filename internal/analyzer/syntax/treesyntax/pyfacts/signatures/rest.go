package signatures

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) rest(fn *ts.Node) syntax.Rest {
	params := fn.ChildByFieldName("parameters", run.lang)
	body := fn.ChildByFieldName("body", run.lang)
	if params == nil || body == nil {
		return syntax.Rest{}
	}
	for idx := range params.NamedChildCount() {
		child := params.NamedChild(idx)
		if name := run.splatName(child); name != "" {
			found := syntax.Rest{Name: name, Line: int(child.StartPoint().Row) + 1}
			found.Reads = run.restReads(body, name)
			return found
		}
	}
	return syntax.Rest{}
}

func (run *scan) splatName(param *ts.Node) string {
	const kindSplat, kindTyped = "list_splat_pattern", "typed_parameter"
	if param.Type(run.lang) == kindTyped && param.NamedChildCount() > 0 {
		param = param.NamedChild(0)
	}
	if param.Type(run.lang) != kindSplat || param.NamedChildCount() == 0 {
		return ""
	}
	return param.NamedChild(0).Text(run.source)
}

func (run *scan) restReads(node *ts.Node, name string) []int {
	lines := make([]int, 0, node.NamedChildCount())
	for idx := range node.NamedChildCount() {
		lines = append(lines, run.nodeReads(node.NamedChild(idx), name)...)
	}
	return lines
}

func (run *scan) nodeReads(child *ts.Node, name string) []int {
	const kindSubscript = "subscript"
	if run.rebinds(child, name) {
		return nil
	}
	if run.isComprehension(child) {
		if lines, isShadowed := run.comprehensionReads(child, name); isShadowed {
			return lines
		}
	}
	var lines []int
	if child.Type(run.lang) == kindSubscript {
		value := child.ChildByFieldName("value", run.lang)
		if value != nil && value.Type(run.lang) == "identifier" &&
			value.Text(run.source) == name {
			lines = append(lines, int(child.StartPoint().Row)+1)
		}
	}
	return append(lines, run.restReads(child, name)...)
}

func (run *scan) rebinds(node *ts.Node, name string) bool {
	kind := node.Type(run.lang)
	if kind != "function_definition" && kind != "lambda" {
		return false
	}
	params := node.ChildByFieldName("parameters", run.lang)
	if params == nil {
		return false
	}
	for idx := range params.NamedChildCount() {
		if run.bindsName(params.NamedChild(idx), name) {
			return true
		}
	}
	return false
}

func (run *scan) bindsName(param *ts.Node, name string) bool {
	if param.Type(run.lang) == "identifier" {
		return param.Text(run.source) == name
	}
	if named := param.ChildByFieldName("name", run.lang); named != nil {
		return named.Text(run.source) == name
	}
	return param.NamedChildCount() > 0 && run.bindsName(param.NamedChild(0), name)
}
