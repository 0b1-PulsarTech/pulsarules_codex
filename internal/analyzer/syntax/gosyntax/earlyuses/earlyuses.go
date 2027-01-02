package earlyuses

import (
	"cmp"
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/calls"
)

const Caps = syntax.CapEarlyUses

const keyMark = "#"

type reader struct {
	fset    *token.FileSet
	callee  func(*ast.CallExpr) syntax.Call
	track   *failures.Tracker
	scanned *ast.BlockStmt
	tested  map[string]bool
	held    map[string]bool
	stack   []ast.Node
	queued  []*ast.FuncLit
	bare    *ast.Ident
	outer   ast.Node
	found   []failures.EarlyUse
}

func Collect(fset *token.FileSet, file *ast.File) []failures.EarlyUse {
	run := &reader{fset: fset, callee: calls.NewCallee(file)}
	for _, decl := range file.Decls {
		if fn, isFunc := decl.(*ast.FuncDecl); isFunc {
			if fn.Body != nil {
				run.body(fn, fn.Body)
			}
			continue
		}
		ast.Inspect(decl, func(node ast.Node) bool {
			lit, isLit := node.(*ast.FuncLit)
			if isLit {
				run.queued = append(run.queued, lit)
			}
			return !isLit
		})
	}
	// A literal is a body of its own, and reading one may queue more.
	for next := 0; next < len(run.queued); next++ {
		run.body(run.queued[next], run.queued[next].Body)
	}
	slices.SortStableFunc(run.found, func(left, right failures.EarlyUse) int {
		return cmp.Or(cmp.Compare(left.Opened, right.Opened), cmp.Compare(left.Line, right.Line))
	})
	return run.found
}

func (run *reader) body(outer ast.Node, block *ast.BlockStmt) {
	run.outer = outer
	run.track = &failures.Tracker{}
	run.scanned, run.tested = block, nil
	run.held = map[string]bool{}
	run.block(block.List)
	for _, use := range run.track.Facts() {
		use.Value, _, _ = strings.Cut(use.Value, keyMark)
		use.Error, _, _ = strings.Cut(use.Error, keyMark)
		run.found = append(run.found, use)
	}
}

func key(ident *ast.Ident) string {
	if ident.Obj == nil {
		return ident.Name
	}
	// The declaration tells a shadow apart from the name it hides.
	return ident.Name + keyMark + strconv.Itoa(int(ident.Obj.Pos()))
}
