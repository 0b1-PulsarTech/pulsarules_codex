package calls

import (
	"go/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) literal(lit *ast.CompositeLit) {
	built := syntax.Call{Line: run.line(lit.Pos()), EndLine: run.line(lit.End())}
	switch typed := literalType(lit.Type).(type) {
	case *ast.Ident:
		built.Name = typed.Name
	case *ast.SelectorExpr:
		built.Name = typed.Sel.Name
		built.Receiver = receiverText(typed.X)
		built.Package = run.packageOf(typed.X)
	default:
		return
	}
	for _, element := range lit.Elts {
		built.Keys = append(built.Keys, literalKey(element))
		built.Args = append(built.Args, run.literalArg(element))
	}
	run.facts.Constructions = append(run.facts.Constructions, built)
}

func literalKey(element ast.Expr) string {
	if pair, isPair := element.(*ast.KeyValueExpr); isPair {
		if key, isIdent := pair.Key.(*ast.Ident); isIdent {
			return key.Name
		}
	}
	return "*"
}
