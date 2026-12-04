package declarations

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *scan) isFunction(value *ts.Node) bool {
	const kindLambda = "lambda"
	return value != nil && value.Type(run.lang) == kindLambda
}

func (run *scan) callee(value *ts.Node) string {
	name := run.text(value.ChildByFieldName("function", run.lang))
	return name[strings.LastIndex(name, ".")+1:]
}

func (run *scan) declaresType(value *ts.Node) bool {
	if value == nil || value.Type(run.lang) != kindCall {
		return false
	}
	switch run.callee(value) {
	case "TypeVar", "ParamSpec", "TypeVarTuple", "NewType":
		return true
	}
	return false
}

func (run *scan) initKind(value *ts.Node) string {
	if value == nil {
		return ""
	}
	switch value.Type(run.lang) {
	case kindCall:
		return "call"
	case "list", "dictionary", "set", "list_comprehension", "dictionary_comprehension",
		"set_comprehension", "generator_expression":
		return "composite"
	}
	return "literal"
}

func (run *scan) allList(assigned []*ts.Node) map[string]bool {
	for _, node := range assigned {
		target := node.ChildByFieldName(fieldLeft, run.lang)
		if target.Text(run.source) != "__all__" {
			continue
		}
		names := map[string]bool{}
		run.collectStrings(node.ChildByFieldName(fieldRight, run.lang), names)
		return names
	}
	return nil
}

func (run *scan) collectStrings(node *ts.Node, names map[string]bool) {
	if node == nil {
		return
	}
	if node.Type(run.lang) == "string" {
		names[strings.Trim(run.text(node), `'"`)] = true
		return
	}
	for idx := range node.NamedChildCount() {
		run.collectStrings(node.NamedChild(idx), names)
	}
}
