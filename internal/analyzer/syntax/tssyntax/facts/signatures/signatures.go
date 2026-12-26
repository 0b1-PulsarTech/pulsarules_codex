package signatures

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapResults | syntax.CapTestFuncs | syntax.CapRest | syntax.CapClosures

func Collect(
	root *ast.SourceFile, text string, nodes []*ast.Node, funcs []syntax.Function,
) []syntax.Signature {
	for idx := range funcs {
		funcs[idx].Test = funcs[idx].TestContainer && funcs[idx].Kind == syntax.FuncClosure
	}
	read := reader{text: text, lines: tsparse.NewLines(text)}
	for idx, node := range nodes {
		funcs[idx].Results = read.results(node)
		funcs[idx].Returns = read.returns(node)
		funcs[idx].Private = isPrivate(node)
		funcs[idx].Rest = read.rest(node)
		funcs[idx].ParamDefaults = paramDefaults(node)
		funcs[idx].ParamTypes = read.paramTypes(node)
	}
	bodiless := scanBodiless(root.AsNode())
	found := make([]syntax.Signature, 0, len(bodiless))
	for _, node := range bodiless {
		found = append(found, syntax.Signature{
			Name:       read.nameOf(node),
			Line:       read.lineOf(node),
			Results:    read.results(node),
			ParamTypes: read.paramTypes(node),
		})
	}
	return found
}
