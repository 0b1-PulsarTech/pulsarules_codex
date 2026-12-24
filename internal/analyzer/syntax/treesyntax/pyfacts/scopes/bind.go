package scopes

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) assignment(node *ts.Node) {
	run.walk(run.field(node, fieldRight))
	run.bind(run.field(node, fieldLeft))
}

func (run *scan) loop(node *ts.Node) {
	run.walk(run.field(node, fieldRight))
	run.bind(run.field(node, fieldLeft))
	run.walk(run.field(node, fieldBody))
	if alternative := run.field(node, "alternative"); alternative != nil {
		run.walk(alternative)
	}
}

func (run *scan) markOuter(node *ts.Node) {
	if run.outer == nil {
		run.outer = map[string]bool{}
	}
	for idx := range node.NamedChildCount() {
		run.outer[node.NamedChild(idx).Text(run.source)] = true
	}
}

func (run *scan) bind(target *ts.Node) {
	if target == nil {
		return
	}
	switch kind := target.Type(run.lang); kind {
	case "identifier":
		run.declare(target)
	case "pattern_list", "tuple_pattern", "list_pattern", "parenthesized_pattern",
		"list_splat_pattern", "dictionary_splat_pattern", kindAsTarget:
		for idx := range target.NamedChildCount() {
			run.bind(target.NamedChild(idx))
		}
	}
}

func (run *scan) declare(name *ts.Node) {
	text := name.Text(run.source)
	if run.outer[text] {
		return
	}
	if run.isLiteralParam {
		run.builder.DeclareLiteralParam(text, run.line(name))
		return
	}
	run.builder.Declare(text, run.line(name))
}

func (run *scan) bindParams(params *ts.Node) {
	if params == nil {
		return
	}
	for idx := range params.NamedChildCount() {
		param := params.NamedChild(idx)
		switch param.Type(run.lang) {
		case "typed_parameter":
			run.bind(param.NamedChild(0))
		case "default_parameter", "typed_default_parameter":
			run.bind(run.field(param, fieldName))
		default:
			run.bind(param)
		}
	}
}
