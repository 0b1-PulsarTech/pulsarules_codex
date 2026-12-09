package scopes

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/scopebuild"
)

const Caps = syntax.CapScopes

type walker struct {
	fset    *token.FileSet
	builder scopebuild.Builder
}

// simplification: function literals are not walked; doing so mostly finds
// `if err := f(); err != nil` in closures, not worth reporting yet. Upgrade
// path: walk FuncLit bodies in stmt.
func Collect(fset *token.FileSet, file *ast.File) []syntax.Scope {
	run := &walker{fset: fset}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Body != nil {
			run.function(fn)
		}
	}
	return run.builder.Scopes()
}

func (run *walker) line(pos token.Pos) int { return run.fset.Position(pos).Line }

func (run *walker) function(fn *ast.FuncDecl) {
	line := run.line(fn.Pos())
	// Package scope: the function's own name is not part of its block.
	run.builder.Enter(line)
	defer run.builder.Leave()
	run.builder.Declare(fn.Name.Name, run.line(fn.Name.Pos()))

	// Go puts the receiver, the parameters, the named results and the body's
	// top-level statements in one block, so the body runs here without a block of its own.
	run.builder.Enter(line)
	defer run.builder.Leave()
	for _, list := range []*ast.FieldList{fn.Recv, fn.Type.Params, fn.Type.Results} {
		run.signature(list)
	}
	run.stmts(fn.Body.List)
}

func (run *walker) signature(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		for _, id := range field.Names {
			run.builder.DeclareSignature(id.Name, run.line(id.Pos()))
		}
	}
}

func (run *walker) declare(id *ast.Ident) {
	if id == nil {
		return
	}
	line := run.line(id.Pos())
	if types.Universe.Lookup(id.Name) != nil {
		run.builder.DeclareBuiltin(id.Name, line)
		return
	}
	run.builder.Declare(id.Name, line)
}

func (run *walker) declareIfIdent(expr ast.Expr) {
	if id, ok := expr.(*ast.Ident); ok {
		run.declare(id)
	}
}

func (run *walker) scoped(pos token.Pos, body func()) {
	run.builder.Enter(run.line(pos))
	defer run.builder.Leave()
	body()
}
