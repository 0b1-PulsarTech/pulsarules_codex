package signatures

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapResults | syntax.CapTestFuncs | syntax.CapRest | syntax.CapClosures |
	syntax.CapFirstStatement

type scan struct {
	lang   *ts.Language
	source []byte
}

func Collect(
	root *ts.Node, lang *ts.Language, source []byte, funcs []syntax.Function,
) []syntax.Signature {
	run := &scan{lang: lang, source: source}
	claimed := make([]bool, len(funcs))
	run.each(root, func(node *ts.Node) {
		name := node.ChildByFieldName("name", lang).Text(source)
		line := int(node.StartPoint().Row) + 1
		for idx := range funcs {
			if claimed[idx] || funcs[idx].Kind == syntax.FuncClosure ||
				funcs[idx].Line != line || funcs[idx].Name != name {
				continue
			}
			claimed[idx] = true
			funcs[idx].Results = run.results(node)
			funcs[idx].Returns = run.typeText(node, "return_type")
			funcs[idx].ParamTypes = run.paramTypes(node)
			funcs[idx].Rest = run.rest(node)
			funcs[idx].ParamDefaults = run.paramDefaults(node)
			funcs[idx].FirstStatement = run.firstStatement(node)
			funcs[idx].Test = run.isTest(node, name)
			return
		}
	})
	return nil
}

func (run *scan) each(node *ts.Node, visit func(*ts.Node)) {
	if node.Type(run.lang) == "function_definition" &&
		node.ChildByFieldName("name", run.lang) != nil {
		visit(node)
	}
	for idx := range node.ChildCount() {
		run.each(node.Child(idx), visit)
	}
}
