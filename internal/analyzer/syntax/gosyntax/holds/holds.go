package holds

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/holdstate"
)

const Caps = syntax.CapHolds

type opening struct {
	hold syntax.Hold
	kept token.Pos
}

type scan struct {
	fset   *token.FileSet
	callee func(*ast.CallExpr) syntax.Call
	stack  []ast.Node
	locals map[token.Pos]*holdstate.State
	opened []opening
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.Hold {
	run := &scan{
		fset:   fset,
		callee: calls.NewCallee(file),
		locals: map[token.Pos]*holdstate.State{},
	}
	ast.Inspect(file, run.visit)
	var holds []syntax.Hold
	for _, opened := range run.opened {
		hold, isKept := holdstate.Of(run.locals, opened.kept).Fill(opened.hold)
		if isKept {
			holds = append(holds, hold)
		}
	}
	return holds
}

func (run *scan) visit(node ast.Node) bool {
	if node == nil {
		run.stack = run.stack[:len(run.stack)-1]
		return true
	}
	switch typed := node.(type) {
	case *ast.AssignStmt:
		run.bind(typed.Lhs, typed.Rhs)
	case *ast.ValueSpec:
		names := make([]ast.Expr, len(typed.Names))
		for idx, name := range typed.Names {
			names[idx] = name
		}
		run.bind(names, typed.Values)
	case *ast.Ident:
		run.use(typed)
	}
	run.stack = append(run.stack, node)
	return true
}

func (run *scan) bind(names, values []ast.Expr) {
	isTuple := len(values) == 1 && len(names) > 1
	if !isTuple && len(names) != len(values) {
		return
	}
	for idx, value := range values {
		call, isCall := ast.Unparen(value).(*ast.CallExpr)
		name, isName := names[idx].(*ast.Ident)
		if !isCall || !isName || name.Name == "_" || name.Obj == nil {
			continue
		}
		named := run.callee(call)
		run.opened = append(run.opened, opening{kept: name.Obj.Pos(), hold: syntax.Hold{
			Line: run.fset.Position(call.Pos()).Line, Handle: name.Name,
			Package: named.Package, Name: named.Name,
			Receiver: named.Receiver, Via: named.Via,
		}})
	}
}

func (run *scan) isLocal(declared token.Pos) bool {
	for _, node := range slices.Backward(run.stack) {
		var body *ast.BlockStmt
		switch fn := node.(type) {
		case *ast.FuncDecl:
			body = fn.Body
		case *ast.FuncLit:
			body = fn.Body
		default:
			continue
		}
		// A parameter and a named result are declared in the signature, outside the body.
		return body != nil && body.Pos() <= declared && declared < body.End()
	}
	return false
}
