package maploops

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapUnorderedLoops

type walker struct {
	fset  *token.FileSet
	scope *scope
	name  string
	body  *ast.BlockStmt
	named map[string]bool
	found []syntax.UnorderedLoop
}

func Collect(fset *token.FileSet, file *ast.File, index *Index) []syntax.UnorderedLoop {
	var found []syntax.UnorderedLoop
	for _, decl := range file.Decls {
		fn, isFunc := decl.(*ast.FuncDecl)
		if !isFunc || fn.Body == nil {
			continue
		}
		sc := &scope{index: index, env: make(map[string]ast.Expr)}
		sc.bind(fn.Recv)
		found = append(found, walk(fset, sc, fn.Name.Name, fn.Type, fn.Body)...)
	}
	return found
}

func walk(
	fset *token.FileSet, sc *scope, name string, sig *ast.FuncType, body *ast.BlockStmt,
) []syntax.UnorderedLoop {
	inner := &scope{index: sc.index, env: maps.Clone(sc.env)}
	inner.bind(sig.Params)
	inner.bind(sig.Results)
	run := &walker{fset: fset, scope: inner, name: name, body: body, named: namedResults(sig)}
	ast.Inspect(body, run.visit)
	return run.found
}

func (run *walker) visit(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.FuncLit:
		run.found = append(
			run.found,
			walk(run.fset, run.scope, run.name, typed.Type, typed.Body)...)
		return false
	case *ast.AssignStmt:
		run.scope.assign(typed)
	case *ast.DeclStmt:
		run.scope.declare(typed)
	case *ast.RangeStmt:
		run.rangeLoop(typed)
	}
	return true
}

func (run *walker) rangeLoop(loop *ast.RangeStmt) {
	kind, unordered := run.scope.container(loop.X)
	if unordered {
		run.emit(loop, kind)
	}
	run.scope.bindRange(loop)
}

func (run *walker) emit(loop *ast.RangeStmt, kind syntax.Container) {
	targets := appendTargets(loop)
	if len(targets) == 0 {
		return
	}
	built := syntax.UnorderedLoop{
		Line:      run.fset.Position(loop.Pos()).Line,
		EndLine:   run.fset.Position(loop.End()).Line,
		Func:      run.name,
		Ranged:    types.ExprString(loop.X),
		Container: kind,
	}
	for _, target := range targets {
		built.Appends = append(built.Appends, run.flow(loop, target))
	}
	run.found = append(run.found, built)
}
