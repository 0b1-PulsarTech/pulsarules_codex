package errortexts

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) check(node ast.Node, stack []*scope) {
	switch typed := node.(type) {
	case *ast.BinaryExpr:
		run.checkBinary(typed, stack)
	case *ast.CallExpr:
		run.checkCall(typed, stack)
	case *ast.SwitchStmt:
		run.checkSwitch(typed, stack)
	}
}

func (run *scan) checkBinary(expr *ast.BinaryExpr, stack []*scope) {
	if expr.Op != token.EQL && expr.Op != token.NEQ {
		return
	}
	if source, ok := run.sourceOf(expr.X, stack); ok {
		if text, known := run.knownText(expr.Y); known {
			run.add(expr.Pos(), source, text)
			return
		}
	}
	if source, ok := run.sourceOf(expr.Y, stack); ok {
		if text, known := run.knownText(expr.X); known {
			run.add(expr.Pos(), source, text)
		}
	}
}

func (run *scan) checkCall(call *ast.CallExpr, stack []*scope) {
	if len(call.Args) != 2 {
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !run.isStringsTest(sel) {
		return
	}
	source, ok := run.sourceOf(call.Args[0], stack)
	if !ok {
		return
	}
	text, known := run.knownText(call.Args[1])
	if !known {
		return
	}
	run.add(call.Pos(), source, text)
}

func (run *scan) isStringsTest(sel *ast.SelectorExpr) bool {
	switch sel.Sel.Name {
	case "Contains", "HasPrefix", "HasSuffix", "EqualFold":
	default:
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok || ident.Obj != nil {
		return false
	}
	if imported, found := run.imports[ident.Name]; found {
		return imported == "strings"
	}
	return ident.Name == "strings"
}

func (run *scan) checkSwitch(stmt *ast.SwitchStmt, stack []*scope) {
	if stmt.Tag == nil || stmt.Body == nil {
		return
	}
	source, ok := run.sourceOf(stmt.Tag, stack)
	if !ok {
		return
	}
	for _, item := range stmt.Body.List {
		clause, isCase := item.(*ast.CaseClause)
		if !isCase {
			continue
		}
		for _, value := range clause.List {
			if text, known := run.knownText(value); known {
				run.add(stmt.Pos(), source, text)
				return
			}
		}
	}
}

func (run *scan) add(pos token.Pos, source, text string) {
	run.facts = append(run.facts, syntax.ErrorText{
		Line: run.fset.Position(pos).Line, Source: source, Text: text,
	})
}
