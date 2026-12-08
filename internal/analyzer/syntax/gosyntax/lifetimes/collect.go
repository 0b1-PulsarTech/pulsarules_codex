package lifetimes

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapLifetimes

type walker struct {
	file             *ast.File
	fset             *token.FileSet
	tickerFieldNames map[string]bool
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.Lifetime {
	walk := walker{
		file: file, fset: fset,
		// A field's type is the same across every function that reads it, so names are file-wide.
		tickerFieldNames: collectTickerFieldNames(file),
	}
	var found []syntax.Lifetime
	ast.Inspect(file, func(node ast.Node) bool {
		params, body := funcSignature(node)
		if body == nil {
			return true
		}
		found = append(found, walk.body(params, body)...)
		return false
	})
	return found
}

func funcSignature(target ast.Node) (*ast.FieldList, *ast.BlockStmt) {
	switch node := target.(type) {
	case *ast.FuncDecl:
		return node.Type.Params, node.Body
	case *ast.FuncLit:
		return node.Type.Params, node.Body
	default:
		return nil, nil
	}
}

func (walk walker) body(params *ast.FieldList, body *ast.BlockStmt) []syntax.Lifetime {
	scope := collectChannelScope(walk.file, params, body, walk.tickerFieldNames)
	labels := collectLoopLabels(body)

	var found []syntax.Lifetime
	ast.Inspect(body, func(node ast.Node) bool {
		if funcLit, ok := node.(*ast.FuncLit); ok {
			found = append(found, walk.body(funcLit.Type.Params, funcLit.Body)...)
			return false
		}
		if goStmt, ok := node.(*ast.GoStmt); ok && isFireAndForgetDone(goStmt) {
			found = append(found, syntax.Lifetime{
				Line: walk.fset.Position(goStmt.Pos()).Line, Kind: syntax.LifetimeDoneGoroutine,
			})
		}
		if shape, ok := tickerLoopShape(node, scope); ok {
			stmt, _ := node.(ast.Stmt)
			found = append(found, syntax.Lifetime{
				Line: walk.fset.Position(shape.forPos).Line,
				Kind: syntax.LifetimeTickerLoop,
				Bounded: containsDoneReceive(shape.body, scope.doneIdents) ||
					loopCanTerminate(shape.body, labels[stmt]),
			})
		}
		return true
	})
	return found
}

func isFireAndForgetDone(goStmt *ast.GoStmt) bool {
	funcLit, ok := goStmt.Call.Fun.(*ast.FuncLit)
	if !ok || funcLit.Body == nil || len(funcLit.Body.List) == 0 {
		return false
	}
	return isDoneReceiveNode(funcLit.Body.List[0], nil)
}
