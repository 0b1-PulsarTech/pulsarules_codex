package twins

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapTwins

type scan struct {
	fset  *token.FileSet
	found []syntax.Twin
}

type scope struct {
	receiver  *ast.FieldList
	signature *ast.FuncType
	body      *ast.BlockStmt
	// exits holds the exit that leaves a node with nothing else left to run.
	exits map[ast.Node]syntax.ExitKind
	types map[string]string
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.Twin {
	run := &scan{fset: fset}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			run.scope(&scope{receiver: fn.Recv, signature: fn.Type, body: fn.Body})
		}
	}
	return run.found
}

func (run *scan) scope(current *scope) {
	current.exits = map[ast.Node]syntax.ExitKind{}
	if current.signature.Results == nil {
		current.exits[current.body] = syntax.ExitReturn
	}
	chained := map[ast.Stmt]bool{}
	ast.Inspect(current.body, func(node ast.Node) bool {
		current.mark(node)
		switch typed := node.(type) {
		case *ast.FuncLit:
			run.scope(&scope{signature: typed.Type, body: typed.Body})
			return false
		case *ast.IfStmt:
			if _, ok := typed.Else.(*ast.IfStmt); ok {
				chained[typed.Else] = true
				return true
			}
			if !chained[typed] {
				run.keep(current, typed)
			}
		}
		return true
	})
}

func (current *scope) mark(node ast.Node) {
	switch typed := node.(type) {
	case *ast.ForStmt:
		current.exits[typed.Body] = syntax.ExitLoop
	case *ast.RangeStmt:
		current.exits[typed.Body] = syntax.ExitLoop
	case *ast.BlockStmt:
		if exit, ok := current.exits[typed]; ok {
			current.markLast(typed.List, exit)
		}
	case *ast.IfStmt:
		current.inherit(typed, typed.Body, typed.Else)
	case *ast.CaseClause:
		current.markLast(typed.Body, current.exits[typed])
	case *ast.CommClause:
		current.markLast(typed.Body, current.exits[typed])
	case *ast.SwitchStmt:
		current.inheritClauses(typed, typed.Body)
	case *ast.TypeSwitchStmt:
		current.inheritClauses(typed, typed.Body)
	case *ast.SelectStmt:
		current.inheritClauses(typed, typed.Body)
	}
}

func (current *scope) inherit(parent ast.Node, children ...ast.Node) {
	if exit, ok := current.exits[parent]; ok {
		for _, child := range children {
			current.exits[child] = exit
		}
	}
}

func (current *scope) inheritClauses(parent ast.Node, body *ast.BlockStmt) {
	for _, clause := range body.List {
		current.inherit(parent, clause)
	}
}

func (current *scope) markLast(list []ast.Stmt, exit syntax.ExitKind) {
	if len(list) > 0 && exit != syntax.ExitNone {
		current.exits[list[len(list)-1]] = exit
	}
}

func (run *scan) keep(current *scope, stmt *ast.IfStmt) {
	twin, ok := run.twin(stmt)
	if !ok {
		return
	}
	if current.types == nil {
		current.types = typesOf(current)
	}
	twin.Types = mentioned(current.types, twin)
	twin.Leave = current.exits[stmt]
	run.found = append(run.found, twin)
}

func (run *scan) twin(stmt *ast.IfStmt) (syntax.Twin, bool) {
	const maxStatements = 3
	other, ok := stmt.Else.(*ast.BlockStmt)
	if !ok || len(other.List) == 0 || len(other.List) > maxStatements ||
		len(other.List) != len(stmt.Body.List) {
		return syntax.Twin{}, false
	}
	then, ok := run.statements(stmt.Body.List)
	if !ok {
		return syntax.Twin{}, false
	}
	otherwise, ok := run.statements(other.List)
	if !ok {
		return syntax.Twin{}, false
	}
	init := ""
	if stmt.Init != nil {
		init = run.text(stmt.Init)
	}
	return syntax.Twin{
		Init:      init,
		Line:      run.fset.Position(stmt.Pos()).Line,
		ElseLine:  run.fset.Position(other.Pos()).Line,
		Condition: run.expr(stmt.Cond),
		Then:      then,
		Else:      otherwise,
		Binds:     boundBy(stmt.Init),
	}, true
}

func boundBy(init ast.Stmt) []string {
	assign, ok := init.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE {
		return nil
	}
	var names []string
	for _, target := range assign.Lhs {
		if ident, isIdent := target.(*ast.Ident); isIdent && ident.Name != "_" {
			names = append(names, ident.Name)
		}
	}
	return names
}
