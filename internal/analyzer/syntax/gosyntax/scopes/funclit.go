package scopes

import "go/ast"

func (run *walker) literals(root ast.Node) {
	ast.Inspect(root, func(node ast.Node) bool {
		literal, isLiteral := node.(*ast.FuncLit)
		if isLiteral {
			run.literal(literal)
		}
		return !isLiteral
	})
}

func (run *walker) exprs(list []ast.Expr) {
	for _, expr := range list {
		run.literals(expr)
	}
}

func (run *walker) optionalExpr(expr ast.Expr) {
	if expr != nil {
		run.literals(expr)
	}
}

func (run *walker) literal(literal *ast.FuncLit) {
	// The literal's block chains to the enclosing ones, so its names are judged against them.
	run.scoped(literal.Pos(), func() {
		run.signature(literal.Type.Params)
		run.signature(literal.Type.Results)
		run.stmts(literal.Body.List)
	})
}
