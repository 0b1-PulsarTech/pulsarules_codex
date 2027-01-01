package twins

import (
	"go/ast"
	"go/printer"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) text(node ast.Node) string {
	var out strings.Builder
	if err := printer.Fprint(&out, run.fset, node); err != nil {
		return ""
	}
	return syntax.OneLine(out.String())
}

func (run *scan) statements(list []ast.Stmt) ([]syntax.Part, bool) {
	parts := make([]syntax.Part, 0, len(list))
	for _, stmt := range list {
		part, ok := run.statement(stmt)
		if !ok {
			return nil, false
		}
		parts = append(parts, part)
	}
	return parts, true
}

func (run *scan) statement(stmt ast.Stmt) (syntax.Part, bool) {
	part := syntax.Part{Text: run.text(stmt)}
	switch typed := stmt.(type) {
	case *ast.AssignStmt:
		if typed.Tok == token.DEFINE || len(typed.Lhs) != 1 || len(typed.Rhs) != 1 {
			return syntax.Part{}, false
		}
		part.Kind, part.Name = syntax.PartAssign, typed.Tok.String()
		part.Parts = run.exprs(typed.Lhs[0], typed.Rhs[0])
	case *ast.IncDecStmt:
		part.Kind, part.Name = syntax.PartStep, typed.Tok.String()
		part.Parts = run.exprs(typed.X)
	case *ast.SendStmt:
		part.Kind, part.Parts = syntax.PartSend, run.exprs(typed.Chan, typed.Value)
	case *ast.ExprStmt:
		call, ok := typed.X.(*ast.CallExpr)
		if !ok {
			return syntax.Part{}, false
		}
		return run.expr(call), true
	default:
		return syntax.Part{}, false
	}
	return part, true
}

func (run *scan) exprs(list ...ast.Expr) []syntax.Part {
	parts := make([]syntax.Part, 0, len(list))
	for _, expr := range list {
		parts = append(parts, run.expr(expr))
	}
	return parts
}

func (run *scan) expr(expr ast.Expr) syntax.Part {
	expr = ast.Unparen(expr)
	part := syntax.Part{Kind: syntax.PartOther, Text: run.text(expr)}
	switch typed := expr.(type) {
	case *ast.Ident:
		part.Kind = syntax.PartName
		switch typed.Name {
		case "true", "false", "nil":
			part.Kind = syntax.PartLiteral
		}
	case *ast.BasicLit:
		part.Kind, part.Name = syntax.PartLiteral, strings.ToLower(typed.Kind.String())
	case *ast.SelectorExpr:
		part.Kind, part.Name = syntax.PartMember, typed.Sel.Name
		part.Parts = run.exprs(typed.X)
	case *ast.IndexExpr:
		part.Kind, part.Parts = syntax.PartIndex, run.exprs(typed.X, typed.Index)
	case *ast.CallExpr:
		part.Kind = syntax.PartCall
		if typed.Ellipsis.IsValid() {
			part.Name = "..."
		}
		part.Parts = append(run.exprs(typed.Fun), run.exprs(typed.Args...)...)
	case *ast.FuncLit:
		part.Kind = syntax.PartFixed
	case *ast.UnaryExpr:
		part.Kind, part.Name = syntax.PartWrap, typed.Op.String()
		part.Parts = run.exprs(typed.X)
	case *ast.StarExpr:
		part.Kind, part.Name, part.Parts = syntax.PartWrap, "*", run.exprs(typed.X)
	case *ast.BinaryExpr:
		part.Kind, part.Name = syntax.PartWrap, typed.Op.String()
		part.Parts = run.exprs(typed.X, typed.Y)
	}
	return part
}
