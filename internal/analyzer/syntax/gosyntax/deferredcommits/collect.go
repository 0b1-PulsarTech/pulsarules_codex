package deferredcommits

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapDeferredCommits

func Collect(fset *token.FileSet, file *ast.File) []syntax.DeferredCommit {
	var found []syntax.DeferredCommit
	ast.Inspect(file, func(node ast.Node) bool {
		funcType, body := funcParts(node)
		for _, site := range inFunction(funcType, body) {
			found = append(found, syntax.DeferredCommit{
				Line: fset.Position(site.pos).Line, PassesError: site.passesError,
			})
		}
		return true
	})
	return found
}

func funcParts(target ast.Node) (*ast.FuncType, *ast.BlockStmt) {
	switch node := target.(type) {
	case *ast.FuncDecl:
		return node.Type, node.Body
	case *ast.FuncLit:
		return node.Type, node.Body
	default:
		return nil, nil
	}
}

func inFunction(funcType *ast.FuncType, body *ast.BlockStmt) []commitSite {
	errName := namedError(funcType)
	if body == nil || errName == "" {
		return nil
	}
	var closures []*ast.FuncLit
	finishers := map[string]bool{}
	isRecovering := false
	inOwnBody(body, func(node ast.Node) {
		switch typed := node.(type) {
		case *ast.DeferStmt:
			isRecovering = isRecovering || mayRecover(typed.Call, errName)
			if closure, ok := typed.Call.Fun.(*ast.FuncLit); ok {
				closures = append(closures, closure)
			}
		case *ast.AssignStmt:
			bindFinisher(finishers, typed.Lhs, typed.Rhs)
		case *ast.ValueSpec:
			bindDeclared(finishers, typed)
		}
	})
	// A recover may set the error before the commit reads it, so nothing is proven.
	if isRecovering {
		return nil
	}
	scan := walker{errName: errName, finishers: finishers}
	for _, closure := range closures {
		scan.follow(closure.Body.List, false)
	}
	return scan.commits
}

func namedError(funcType *ast.FuncType) string {
	if funcType == nil || funcType.Results == nil {
		return ""
	}
	for _, field := range funcType.Results.List {
		ident, ok := field.Type.(*ast.Ident)
		if ok && ident.Name == "error" && len(field.Names) > 0 {
			return field.Names[len(field.Names)-1].Name
		}
	}
	return ""
}

func inOwnBody(root ast.Node, visit func(ast.Node)) {
	ast.Inspect(root, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		if node != nil {
			visit(node)
		}
		return true
	})
}

func mayRecover(deferred *ast.CallExpr, errName string) bool {
	found := false
	ast.Inspect(deferred, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.CallExpr:
			found = found || strings.Contains(strings.ToLower(calleeName(typed)), "recover")
		case *ast.UnaryExpr:
			found = found || typed.Op == token.AND && isIdent(typed.X, errName)
		}
		return !found
	})
	return found
}

func calleeName(call *ast.CallExpr) string { return lastName(call.Fun) }

func lastName(expr ast.Expr) string {
	switch named := expr.(type) {
	case *ast.Ident:
		return named.Name
	case *ast.SelectorExpr:
		return named.Sel.Name
	default:
		return ""
	}
}

func isIdent(expr ast.Expr, name string) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && ident.Name == name
}
