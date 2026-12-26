package errortexts

import (
	"go/ast"
	"go/token"
	"slices"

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
	ast.Walk(&visitor{run: run}, file)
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
		next.stack = pushScope(walker.stack)
	case *ast.ForStmt:
		next.stack = pushScope(walker.stack)
		hideFor(next.stack[len(next.stack)-1], typed.Init)
	case *ast.RangeStmt:
		next.stack = pushScope(walker.stack)
		hideIdent(next.stack[len(next.stack)-1], typed.Key)
		hideIdent(next.stack[len(next.stack)-1], typed.Value)
	}
	switch typed := node.(type) {
	case *ast.AssignStmt:
		walker.run.recordAssign(walker.stack, typed)
	case *ast.ValueSpec:
		walker.run.recordValueSpec(walker.stack, typed, walker.constDecl)
	case *ast.IncDecStmt:
		hideIdent(topScope(walker.stack), typed.X)
	}
	walker.run.check(node, walker.stack)
	return next
}

func pushScope(stack textalias.Stack[ast.Expr]) textalias.Stack[ast.Expr] {
	return append(slices.Clone(stack), &textalias.Scope[ast.Expr]{})
}

func topScope(stack textalias.Stack[ast.Expr]) *textalias.Scope[ast.Expr] {
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

func (run *scan) enterFunction(
	stack textalias.Stack[ast.Expr], fn *ast.FuncType, recv *ast.FieldList,
) textalias.Stack[ast.Expr] {
	stack = pushScope(stack)
	scope := stack[len(stack)-1]
	hideFields(scope, recv)
	if fn != nil {
		hideFields(scope, fn.Params)
		hideFields(scope, fn.Results)
	}
	return stack
}

func hideFields(scope *textalias.Scope[ast.Expr], fields *ast.FieldList) {
	if scope == nil || fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			if name.Name != "_" {
				scope.Hide(name.Name, textalias.Span{})
			}
		}
	}
}

func hideFor(scope *textalias.Scope[ast.Expr], init ast.Stmt) {
	assign, ok := init.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE || scope == nil {
		return
	}
	for _, expr := range assign.Lhs {
		hideIdent(scope, expr)
	}
}

func hideIdent(scope *textalias.Scope[ast.Expr], expr ast.Expr) {
	if scope == nil {
		return
	}
	ident, ok := expr.(*ast.Ident)
	if ok && ident.Name != "_" {
		scope.Hide(ident.Name, textalias.Span{})
	}
}

func spanOf(node ast.Node) textalias.Span {
	return textalias.Span{From: int(node.Pos()), To: int(node.End())}
}

func (run *scan) recordAssign(stack textalias.Stack[ast.Expr], stmt *ast.AssignStmt) {
	scope := topScope(stack)
	if scope == nil {
		return
	}
	direct := len(stmt.Lhs) == 1 && len(stmt.Rhs) == 1 &&
		(stmt.Tok == token.ASSIGN || stmt.Tok == token.DEFINE)
	if direct {
		if ident, ok := stmt.Lhs[0].(*ast.Ident); ok {
			scope.Assign(ident.Name, stmt.Rhs[0], spanOf(stmt))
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
	scope := topScope(stack)
	if scope == nil || constDecl {
		return
	}
	direct := len(spec.Names) == 1 && len(spec.Values) == 1
	if direct {
		if spec.Names[0].Name != "_" {
			scope.Assign(spec.Names[0].Name, spec.Values[0], spanOf(spec))
			return
		}
	}
	for _, name := range spec.Names {
		if name.Name != "_" {
			scope.Hide(name.Name, textalias.Span{})
		}
	}
}
