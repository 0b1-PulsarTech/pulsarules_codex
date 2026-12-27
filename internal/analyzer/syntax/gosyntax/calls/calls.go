package calls

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapCalls | syntax.CapRefs | syntax.CapFields

type Facts struct {
	Calls   []syntax.Call
	Escapes []syntax.Escape
	Refs    []syntax.Ref
	Fields  []syntax.Field

	Constructions []syntax.Call
}

type scan struct {
	fset     *token.FileSet
	imports  map[string]string
	dots     []string
	assigned map[*ast.CallExpr]string
	targets  map[*ast.CallExpr][]string
	compared map[*ast.CallExpr]bool
	deferred map[*ast.CallExpr]bool
	facts    Facts
}

func Collect(fset *token.FileSet, file *ast.File) Facts {
	run := &scan{
		fset: fset, assigned: assignTargets(file), targets: multiTargets(file),
		compared: comparedCalls(file), deferred: deferredCalls(file),
	}
	run.imports, run.dots = importPaths(file)
	run.importRefs(file)
	ast.Inspect(file, run.visit)
	return run.facts
}

func (run *scan) visit(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.CallExpr:
		built := run.call(typed)
		run.facts.Calls = append(run.facts.Calls, built)
		built.DeferredInLoop = false
		for _, dotted := range run.dotPaths(typed.Fun) {
			built.Package = dotted
			run.facts.Calls = append(run.facts.Calls, built)
		}
	case *ast.StructType:
		run.fields(typed)
	case *ast.CompositeLit:
		run.literal(typed)
	}
	for _, expr := range producedValues(node) {
		run.ref(expr)
	}
	run.escapes(node)
	return true
}

func (run *scan) line(pos token.Pos) int { return run.fset.Position(pos).Line }

func (run *scan) call(call *ast.CallExpr) syntax.Call {
	built := syntax.Call{
		Line:           run.line(call.Pos()),
		EndLine:        run.line(call.End()),
		Assign:         run.assigned[call],
		Targets:        run.targets[call],
		Compared:       run.compared[call],
		DeferredInLoop: run.deferred[call],
	}
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		built.Name = fun.Name
	case *ast.SelectorExpr:
		built.Name = fun.Sel.Name
		built.Receiver = receiverText(fun.X)
		built.Package = run.packageOf(fun.X)
		if built.Receiver == "" {
			built.Via = pathOf(fun)
		}
	}
	for _, expr := range call.Args {
		built.Args = append(built.Args, run.arg(expr))
	}
	return built
}

func (run *scan) packageOf(expr ast.Expr) string {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Obj != nil {
		return ""
	}
	return run.imports[ident.Name]
}

func (run *scan) dotPaths(expr ast.Expr) []string {
	if ident, ok := ast.Unparen(expr).(*ast.Ident); ok && ident.Obj == nil {
		return run.dots
	}
	return nil
}

func receiverText(expr ast.Expr) string {
	switch expr.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return types.ExprString(expr)
	}
	return ""
}

func pathOf(expr ast.Expr) string {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.CallExpr:
		return pathOf(typed.Fun)
	case *ast.SelectorExpr:
		if base := pathOf(typed.X); base != "" {
			return base + "." + typed.Sel.Name
		}
	}
	return ""
}

func assignTargets(file *ast.File) map[*ast.CallExpr]string {
	targets := map[*ast.CallExpr]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		lhs, rhs := bindingSides(node)
		if len(lhs) != len(rhs) {
			return true
		}
		for idx, value := range rhs {
			call, isCall := value.(*ast.CallExpr)
			name, isIdent := lhs[idx].(*ast.Ident)
			if isCall && isIdent {
				targets[call] = name.Name
			}
		}
		return true
	})
	return targets
}

func comparedCalls(file *ast.File) map[*ast.CallExpr]bool {
	compared := map[*ast.CallExpr]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		binary, ok := node.(*ast.BinaryExpr)
		if !ok || (binary.Op != token.EQL && binary.Op != token.NEQ) {
			return true
		}
		for _, operand := range []ast.Expr{binary.X, binary.Y} {
			if call, isCall := ast.Unparen(operand).(*ast.CallExpr); isCall {
				compared[call] = true
			}
		}
		return true
	})
	return compared
}

func bindingSides(node ast.Node) (names, values []ast.Expr) {
	switch typed := node.(type) {
	case *ast.AssignStmt:
		return typed.Lhs, typed.Rhs
	case *ast.ValueSpec:
		for _, name := range typed.Names {
			names = append(names, name)
		}
		return names, typed.Values
	}
	return nil, nil
}
