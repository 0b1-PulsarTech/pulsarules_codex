package signatures

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func restOf(fset *token.FileSet, fn *ast.FuncType, body *ast.BlockStmt) syntax.Rest {
	ident := variadicIdent(fn)
	if ident == nil || body == nil {
		return syntax.Rest{}
	}
	rest := syntax.Rest{Name: ident.Name, Line: fset.Position(ident.Pos()).Line}
	// The top-level block is the parameter scope: redeclaring there is illegal Go,
	// so only nested blocks can shadow the variadic name.
	walker := scope{name: ident.Name, report: func(index *ast.IndexExpr, _ string) {
		rest.Reads = append(rest.Reads, fset.Position(index.Pos()).Line)
	}}
	walker.topStmts(body.List)
	return rest
}

func variadicIdent(fn *ast.FuncType) *ast.Ident {
	params := fn.Params.List
	if len(params) == 0 {
		return nil
	}
	last := params[len(params)-1]
	if _, ok := last.Type.(*ast.Ellipsis); !ok || len(last.Names) == 0 {
		return nil
	}
	return last.Names[len(last.Names)-1]
}
