package typeflows

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/shapes"
)

const Caps = syntax.CapTypeFlows

type collector struct {
	fset  *token.FileSet
	qual  *shapes.Qualifier
	flows []syntax.TypeFlow
}

func Collect(fset *token.FileSet, file *ast.File, qual *shapes.Qualifier) []syntax.TypeFlow {
	found := &collector{fset: fset, qual: qual}
	for _, decl := range file.Decls {
		switch typed := decl.(type) {
		case *ast.FuncDecl:
			found.function(typed)
		case *ast.GenDecl:
			found.ports(typed)
		}
	}
	return found.flows
}

func (found *collector) function(fn *ast.FuncDecl) {
	scoped := found.qual.Scoped(fn.Type.TypeParams, receiverParams(fn.Recv))
	name := fn.Name.Name
	inputs := fieldTypes(fn.Recv)
	if len(inputs) > 0 {
		name = typeName(inputs[0]) + "." + name
	}
	inputs = append(inputs, fieldTypes(fn.Type.Params)...)
	flow := syntax.TypeFlow{
		Func:    name,
		Line:    found.fset.Position(fn.Pos()).Line,
		Inputs:  scoped.Refs(inputs...),
		Outputs: scoped.Refs(fieldTypes(fn.Type.Results)...),
	}
	if fn.Body != nil {
		flow.Builds = scoped.Refs(literalTypes(fn.Body)...)
	}
	found.flows = append(found.flows, flow)
}

func (found *collector) ports(decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		typed, isType := spec.(*ast.TypeSpec)
		if !isType {
			continue
		}
		body, isInterface := typed.Type.(*ast.InterfaceType)
		if !isInterface {
			continue
		}
		scoped := found.qual.Scoped(typed.TypeParams)
		for _, method := range body.Methods.List {
			sig, isFunc := method.Type.(*ast.FuncType)
			if !isFunc || len(method.Names) == 0 {
				continue
			}
			found.flows = append(found.flows, syntax.TypeFlow{
				Func:    typed.Name.Name + "." + method.Names[0].Name,
				Line:    found.fset.Position(method.Pos()).Line,
				Port:    true,
				Inputs:  scoped.Refs(fieldTypes(sig.Params)...),
				Outputs: scoped.Refs(fieldTypes(sig.Results)...),
			})
		}
	}
}

func fieldTypes(list *ast.FieldList) []ast.Expr {
	if list == nil {
		return nil
	}
	exprs := make([]ast.Expr, 0, len(list.List))
	for _, field := range list.List {
		exprs = append(exprs, field.Type)
	}
	return exprs
}

func literalTypes(body *ast.BlockStmt) []ast.Expr {
	var exprs []ast.Expr
	ast.Inspect(body, func(node ast.Node) bool {
		if lit, isLit := node.(*ast.CompositeLit); isLit && lit.Type != nil {
			exprs = append(exprs, lit.Type)
		}
		return true
	})
	return exprs
}

func typeName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return typeName(typed.X)
	case *ast.IndexExpr:
		return typeName(typed.X)
	case *ast.IndexListExpr:
		return typeName(typed.X)
	case *ast.Ident:
		return typed.Name
	}
	return ""
}

func receiverParams(recv *ast.FieldList) *ast.FieldList {
	if recv == nil || len(recv.List) == 0 {
		return nil
	}
	var args []ast.Expr
	switch typed := recvBase(recv.List[0].Type).(type) {
	case *ast.IndexExpr:
		args = []ast.Expr{typed.Index}
	case *ast.IndexListExpr:
		args = typed.Indices
	}
	params := &ast.FieldList{}
	for _, arg := range args {
		if ident, isIdent := arg.(*ast.Ident); isIdent {
			params.List = append(params.List, &ast.Field{Names: []*ast.Ident{ident}})
		}
	}
	return params
}

func recvBase(expr ast.Expr) ast.Expr {
	if star, isStar := expr.(*ast.StarExpr); isStar {
		return star.X
	}
	return expr
}
