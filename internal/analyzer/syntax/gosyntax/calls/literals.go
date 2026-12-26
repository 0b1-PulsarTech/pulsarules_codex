package calls

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) literal(lit *ast.CompositeLit) {
	built := syntax.Call{Line: run.line(lit.Pos()), EndLine: run.line(lit.End())}
	switch typed := literalType(lit.Type).(type) {
	case *ast.Ident:
		built.Name = typed.Name
	case *ast.SelectorExpr:
		built.Name = typed.Sel.Name
		built.Receiver = receiverText(typed.X)
		built.Package = run.packageOf(typed.X)
	default:
		return
	}
	for _, element := range lit.Elts {
		built.Keys = append(built.Keys, literalKey(element))
		built.Args = append(built.Args, run.literalArg(element))
	}
	run.facts.Constructions = append(run.facts.Constructions, built)
}

func literalKey(element ast.Expr) string {
	if pair, isPair := element.(*ast.KeyValueExpr); isPair {
		if key, isIdent := pair.Key.(*ast.Ident); isIdent {
			return key.Name
		}
	}
	return "*"
}

func (run *scan) interpolated(expr ast.Expr) bool {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		member, ok := typed.Fun.(*ast.SelectorExpr)
		return ok && run.packageOf(member.X) == "fmt" &&
			strings.HasPrefix(member.Sel.Name, "Sprint")
	case *ast.BinaryExpr:
		return typed.Op == token.ADD && holdsText(typed) && !isConstant(typed)
	}
	return false
}

func holdsText(expr ast.Expr) bool {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return typed.Kind == token.STRING
	case *ast.BinaryExpr:
		return holdsText(typed.X) || holdsText(typed.Y)
	}
	return false
}

func isConstant(expr ast.Expr) bool {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		return typed.Obj != nil && typed.Obj.Kind == ast.Con
	case *ast.BinaryExpr:
		return isConstant(typed.X) && isConstant(typed.Y)
	}
	return false
}
