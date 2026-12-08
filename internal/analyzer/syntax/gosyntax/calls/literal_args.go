package calls

import (
	"go/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) literalArg(element ast.Expr) syntax.Arg {
	pair, isPair := element.(*ast.KeyValueExpr)
	if !isPair {
		return run.arg(element)
	}
	built := run.arg(pair.Value)
	if key, isIdent := pair.Key.(*ast.Ident); isIdent {
		built.Key = key.Name
	}
	return built
}
