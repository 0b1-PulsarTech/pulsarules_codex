package errortexts

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

const Caps = syntax.CapErrorTexts

type scan struct {
	fset      *token.FileSet
	constants map[string]string
	imports   map[string]string
	facts     []syntax.ErrorText
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.ErrorText {
	run := &scan{fset: fset, constants: constantsOf(file), imports: importsOf(file)}
	ast.Walk(&visitor{run: run, stack: textalias.Stack[ast.Expr]{}.Push()}, file)
	return run.facts
}

type visitor struct {
	run       *scan
	stack     textalias.Stack[ast.Expr]
	constDecl bool
}

func (walker *visitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	next := &visitor{run: walker.run, stack: walker.stack, constDecl: walker.constDecl}
	switch typed := node.(type) {
	case *ast.GenDecl:
		next.constDecl = typed.Tok == token.CONST
	case *ast.FuncDecl:
		next.stack = walker.run.enterFunction(walker.stack, typed.Type, typed.Recv)
	case *ast.FuncLit:
		next.stack = walker.run.enterFunction(walker.stack, typed.Type, nil)
	case *ast.BlockStmt, *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt,
		*ast.CaseClause, *ast.CommClause:
		next.stack = walker.stack.Push()
	case *ast.ForStmt:
		next.stack = walker.stack.Push()
		hideFor(next.stack.Top(), typed.Init)
	case *ast.RangeStmt:
		next.stack = walker.stack.Push()
		hideIdent(next.stack.Top(), typed.Key)
		hideIdent(next.stack.Top(), typed.Value)
	}
	switch typed := node.(type) {
	case *ast.AssignStmt:
		walker.run.recordAssign(walker.stack, typed)
	case *ast.ValueSpec:
		walker.run.recordValueSpec(walker.stack, typed, walker.constDecl)
	case *ast.IncDecStmt:
		hideIdent(walker.stack.Top(), typed.X)
	case *ast.SwitchStmt:
		if assign, ok := typed.Init.(*ast.AssignStmt); ok {
			walker.run.recordAssign(next.stack, assign)
			walker.run.check(node, next.stack)
			return next
		}
	}
	walker.run.check(node, walker.stack)
	return next
}

func (run *scan) enterFunction(
	stack textalias.Stack[ast.Expr], fn *ast.FuncType, recv *ast.FieldList,
) textalias.Stack[ast.Expr] {
	stack = stack.Push()
	scope := stack.Top()
	hideFields(scope, recv)
	if fn != nil {
		hideFields(scope, fn.Params)
		hideFields(scope, fn.Results)
	}
	return stack
}

func hideFields(scope textalias.Scope[ast.Expr], fields *ast.FieldList) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			hideIdent(scope, name)
		}
	}
}

func hideFor(scope textalias.Scope[ast.Expr], init ast.Stmt) {
	assign, ok := init.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE {
		return
	}
	for _, expr := range assign.Lhs {
		hideIdent(scope, expr)
	}
}

func hideIdent(scope textalias.Scope[ast.Expr], expr ast.Expr) {
	ident, ok := expr.(*ast.Ident)
	if ok && ident.Name != "_" {
		scope.Hide(ident.Name, int(ident.End()))
	}
}

func (run *scan) recordAssign(stack textalias.Stack[ast.Expr], stmt *ast.AssignStmt) {
	scope := stack.Top()
	direct := len(stmt.Lhs) == 1 && len(stmt.Rhs) == 1 &&
		(stmt.Tok == token.ASSIGN || stmt.Tok == token.DEFINE)
	if direct {
		if ident, ok := stmt.Lhs[0].(*ast.Ident); ok {
			scope.Assign(ident.Name, stmt.Rhs[0], int(stmt.End()))
			return
		}
	}
	for _, expr := range stmt.Lhs {
		hideIdent(scope, expr)
	}
}

func (run *scan) recordValueSpec(
	stack textalias.Stack[ast.Expr], spec *ast.ValueSpec, constDecl bool,
) {
	scope := stack.Top()
	if constDecl {
		return
	}
	if len(spec.Names) == 1 && len(spec.Values) == 1 {
		scope.Assign(spec.Names[0].Name, spec.Values[0], int(spec.End()))
		return
	}
	for _, name := range spec.Names {
		hideIdent(scope, name)
	}
}
