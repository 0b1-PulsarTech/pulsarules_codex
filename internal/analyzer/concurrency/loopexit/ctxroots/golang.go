package ctxroots

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type Checker struct {
	position finding.Reporter
	fresh    finding.Reporter
}

func New(analyzerID string) Checker {
	return Checker{
		position: finding.NewReporter(
			analyzerID+"/position", finding.SeverityWarning, finding.CatAST,
		),
		fresh: finding.NewReporter(
			analyzerID+"/fresh-root", finding.SeverityWarning, finding.CatAST,
		),
	}
}

type contextRoots struct {
	fset     *token.FileSet
	path     string
	comments []*ast.CommentGroup
	position finding.Reporter
	fresh    finding.Reporter
	found    []finding.Finding
	depth    int
}

func (checker Checker) Go(fset *token.FileSet, path string, file *ast.File) []finding.Finding {
	roots := &contextRoots{
		fset:     fset,
		path:     path,
		comments: file.Comments,
		position: checker.position,
		fresh:    checker.fresh,
	}
	roots.visit(file)
	return roots.found
}

func (roots *contextRoots) visit(root ast.Node) {
	ast.Inspect(root, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			roots.checkPosition(typed.Type)
			if typed.Body != nil {
				roots.enter(typed.Type, typed.Body, 0)
			}
			return false
		case *ast.FuncLit:
			roots.enter(typed.Type, typed.Body, roots.depth)
			return false
		case *ast.TypeSpec:
			if signature, ok := typed.Type.(*ast.FuncType); ok {
				roots.checkPosition(signature)
			}
		case *ast.InterfaceType:
			roots.checkInterface(typed)
		case *ast.CallExpr:
			if roots.depth > 0 && isRootContextCall(typed) {
				roots.reportFresh(typed)
			}
		}
		return true
	})
}

func (roots *contextRoots) enter(signature *ast.FuncType, body *ast.BlockStmt, inherited int) {
	outer := roots.depth
	roots.depth = inherited
	if hasContextParam(signature) {
		roots.depth++
	}
	roots.visit(body)
	roots.depth = outer
}

func (roots *contextRoots) checkInterface(iface *ast.InterfaceType) {
	for _, method := range iface.Methods.List {
		if signature, ok := method.Type.(*ast.FuncType); ok {
			roots.checkPosition(signature)
		}
	}
}

func (roots *contextRoots) checkPosition(signature *ast.FuncType) {
	index := 0
	for _, field := range signature.Params.List {
		count := max(len(field.Names), 1)
		if isContextType(field.Type) && index > 0 && !isBlank(field) &&
			!onlyTestingBefore(signature, index) {
			roots.found = append(roots.found, roots.position.At(
				roots.path, roots.fset.Position(field.Pos()).Line,
				"context.Context is parameter "+strconv.Itoa(index+1)+", not the first",
				"make ctx the first parameter",
			))
		}
		index += count
	}
}

func (roots *contextRoots) reportFresh(call *ast.CallExpr) {
	line := roots.fset.Position(call.Pos()).Line
	if roots.isDetached(line) {
		return
	}
	roots.found = append(roots.found, roots.fresh.At(
		roots.path,
		line,
		"a fresh root context is created where a ctx parameter is in scope",
		"derive from ctx, use context.WithoutCancel(ctx) to detach, or tag it with // detach: <why>",
	))
}

func (roots *contextRoots) isDetached(line int) bool {
	for _, group := range roots.comments {
		for _, comment := range group.List {
			at := roots.fset.Position(comment.Pos()).Line
			if (at == line || at == line-1) && isDetachComment(comment.Text) {
				return true
			}
		}
	}
	return false
}
