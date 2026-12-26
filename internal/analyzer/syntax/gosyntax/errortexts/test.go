package errortexts

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

func (run *scan) check(node ast.Node, stack textalias.Stack[ast.Expr]) {
	switch typed := node.(type) {
	case *ast.BinaryExpr:
		run.checkBinary(typed, stack)
	case *ast.CallExpr:
		run.checkCall(typed, stack)
	case *ast.SwitchStmt:
		run.checkSwitch(typed, stack)
	}
}

func (run *scan) checkBinary(expr *ast.BinaryExpr, stack textalias.Stack[ast.Expr]) {
	if expr.Op != token.EQL && expr.Op != token.NEQ {
		return
	}
	at := int(expr.Pos())
	if source, ok := run.sourceOf(expr.X, stack, at); ok {
		if text, known := run.knownText(expr.Y, stack, at); known {
			run.add(expr.Pos(), source, text)
			return
		}
	}
	if source, ok := run.sourceOf(expr.Y, stack, at); ok {
		if text, known := run.knownText(expr.X, stack, at); known {
			run.add(expr.Pos(), source, text)
		}
	}
}

func (run *scan) checkCall(call *ast.CallExpr, stack textalias.Stack[ast.Expr]) {
	if len(call.Args) != 2 {
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !run.isStringsFunc(
		sel, "Contains", "HasPrefix", "HasSuffix", "EqualFold",
	) {
		return
	}
	at := int(call.Pos())
	source, ok := run.sourceOf(call.Args[0], stack, at)
	if !ok {
		return
	}
	text, known := run.knownText(call.Args[1], stack, at)
	if !known {
		return
	}
	run.add(call.Pos(), source, text)
}

func (run *scan) checkSwitch(stmt *ast.SwitchStmt, stack textalias.Stack[ast.Expr]) {
	if stmt.Tag == nil || stmt.Body == nil {
		return
	}
	at := int(stmt.Tag.Pos())
	source, ok := run.sourceOf(stmt.Tag, stack, at)
	if !ok {
		return
	}
	for _, item := range stmt.Body.List {
		clause, isCase := item.(*ast.CaseClause)
		if !isCase {
			continue
		}
		for _, value := range clause.List {
			if text, known := run.knownText(value, stack, at); known {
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
