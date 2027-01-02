package earlyuses

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func (run *reader) write(targets ...ast.Expr) {
	// A write only ends a pair that waits.
	if run.track.IsIdle() {
		return
	}
	for _, target := range targets {
		if ident, isName := target.(*ast.Ident); isName && ident.Name != "_" {
			run.track.Write(key(ident))
		}
	}
}

func (run *reader) assign(stmt *ast.AssignStmt) {
	// A compound assignment reads its target, so it writes no new value over it.
	if stmt.Tok == token.ASSIGN || stmt.Tok == token.DEFINE {
		run.write(stmt.Lhs...)
		run.bind(stmt.Lhs, stmt.Rhs)
	}
}

func (run *reader) declare(spec *ast.ValueSpec) {
	names := make([]ast.Expr, len(spec.Names))
	for at, name := range spec.Names {
		names[at] = name
	}
	run.write(names...)
	run.bind(names, spec.Values)
}

func (run *reader) bind(names, values []ast.Expr) {
	if len(names) < 2 || len(values) != 1 {
		return
	}
	call, isCall := ast.Unparen(values[0]).(*ast.CallExpr)
	last, isName := names[len(names)-1].(*ast.Ident)
	if !isCall || !isName || last.Name == "_" {
		return
	}
	keys := make([]string, len(names)-1)
	for at, name := range names[:len(names)-1] {
		if ident, isIdent := name.(*ast.Ident); isIdent && ident.Name != "_" {
			keys[at] = key(ident)
		}
	}
	// A literal declared earlier may check the error out of sight of the reads.
	isHeld := func(name string) bool { return run.held[name] }
	if isHeld(key(last)) || slices.ContainsFunc(keys, isHeld) ||
		!slices.ContainsFunc(keys, func(name string) bool { return name != "" }) {
		return
	}
	named, isNamed := run.target(call)
	if !isNamed {
		return
	}
	run.track.Bind(failures.EarlyUse{
		Opened: run.fset.Position(last.Pos()).Line, Error: key(last),
		Package: named.Package, Name: named.Name, Receiver: named.Receiver, Via: named.Via,
		Count: len(names), ErrorTested: run.isTested(key(last)),
	}, keys)
}
