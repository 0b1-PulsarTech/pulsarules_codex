package errortexts

import (
	"go/ast"
	"go/token"
	"path"
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapErrorTexts

type assignment struct {
	count int
	rhs   ast.Expr
}

type scope struct {
	assignments map[string]*assignment
}

type scan struct {
	fset      *token.FileSet
	constants map[string]string
	imports   map[string]string
	facts     []syntax.ErrorText
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.ErrorText {
	run := &scan{fset: fset, constants: constantsOf(file), imports: importsOf(file)}
	ast.Walk(&visitor{run: run}, file)
	return run.facts
}

type visitor struct {
	run   *scan
	stack []*scope
}

func (walker *visitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	switch typed := node.(type) {
	case *ast.FuncDecl:
		if typed.Body == nil {
			return &visitor{run: walker.run, stack: walker.stack}
		}
		return &visitor{
			run:   walker.run,
			stack: pushScope(walker.stack, walker.run.scopeOf(typed.Body)),
		}
	case *ast.FuncLit:
		return &visitor{
			run:   walker.run,
			stack: pushScope(walker.stack, walker.run.scopeOf(typed.Body)),
		}
	}
	walker.run.check(node, walker.stack)
	return &visitor{run: walker.run, stack: walker.stack}
}

func pushScope(stack []*scope, added *scope) []*scope {
	return append(slices.Clone(stack), added)
}

func (run *scan) scopeOf(body *ast.BlockStmt) *scope {
	found := &scope{assignments: map[string]*assignment{}}
	ast.Inspect(body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			run.recordAssign(found, typed)
		case *ast.ValueSpec:
			run.recordValueSpec(found, typed)
		}
		return true
	})
	return found
}

func (run *scan) recordAssign(found *scope, stmt *ast.AssignStmt) {
	direct := len(stmt.Lhs) == 1 && len(stmt.Rhs) == 1 &&
		(stmt.Tok == token.ASSIGN || stmt.Tok == token.DEFINE)
	for idx, expr := range stmt.Lhs {
		ident, ok := expr.(*ast.Ident)
		if !ok {
			continue
		}
		var rhs ast.Expr
		if direct && idx == 0 {
			rhs = stmt.Rhs[0]
		}
		addAssignment(found, ident.Name, rhs)
	}
}

func (run *scan) recordValueSpec(found *scope, spec *ast.ValueSpec) {
	if len(spec.Values) == 0 {
		return
	}
	direct := len(spec.Names) == 1 && len(spec.Values) == 1
	for idx, name := range spec.Names {
		var rhs ast.Expr
		if direct && idx == 0 {
			rhs = spec.Values[0]
		}
		addAssignment(found, name.Name, rhs)
	}
}

func addAssignment(found *scope, name string, rhs ast.Expr) {
	item := found.assignments[name]
	if item == nil {
		item = &assignment{}
		found.assignments[name] = item
	}
	item.count++
	if item.count > 1 {
		item.rhs = nil
		return
	}
	item.rhs = rhs
}

func importsOf(file *ast.File) map[string]string {
	named := make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		switch {
		case spec.Name == nil:
			named[path.Base(got)] = got
		case spec.Name.Name != "_" && spec.Name.Name != ".":
			named[spec.Name.Name] = got
		}
	}
	return named
}
