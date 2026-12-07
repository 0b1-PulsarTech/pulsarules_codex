package signatures

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const closureName = "function literal"

func Closures(fset *token.FileSet, file *ast.File) []syntax.Function {
	var found []syntax.Function
	ast.Inspect(file, func(node ast.Node) bool {
		if lit, ok := node.(*ast.FuncLit); ok {
			found = append(found, closure(fset, lit))
		}
		return true
	})
	return found
}

func closure(fset *token.FileSet, lit *ast.FuncLit) syntax.Function {
	return syntax.Function{
		Name:           closureName,
		Kind:           syntax.FuncClosure,
		Line:           fset.Position(lit.Pos()).Line,
		BodyStart:      fset.Position(lit.Body.Lbrace).Line,
		BodyEnd:        fset.Position(lit.Body.Rbrace).Line,
		Results:        resultsOf(lit.Type.Results),
		ParamTypes:     paramTypesOf(lit.Type.Params),
		FirstStatement: firstStatement(fset, lit.Body),
		Rest:           restOf(fset, lit.Type, lit.Body),
	}
}

func firstStatement(fset *token.FileSet, body *ast.BlockStmt) int {
	if len(body.List) == 0 {
		return 0
	}
	return fset.Position(body.List[0].Pos()).Line
}
