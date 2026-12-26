package settings

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapSettings

type scan struct {
	fset  *token.FileSet
	found []syntax.Setting
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.Setting {
	run := &scan{fset: fset}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.CompositeLit:
			run.literal(typed)
		case *ast.AssignStmt:
			run.assignment(typed)
		}
		return true
	})
	return run.found
}

func (run *scan) literal(lit *ast.CompositeLit) {
	names := make([]string, 0, len(lit.Elts))
	pairs := make([]*ast.KeyValueExpr, 0, len(lit.Elts))
	for _, elt := range lit.Elts {
		pair, isPair := elt.(*ast.KeyValueExpr)
		if !isPair {
			continue
		}
		if key, isName := pair.Key.(*ast.Ident); isName {
			names, pairs = append(names, key.Name), append(pairs, pair)
		}
	}
	// One string for the whole literal, since a generated table can hold thousands of keys.
	beside := strings.Join(names, " ")
	for idx, pair := range pairs {
		run.add(pair.Key.Pos(), syntax.Setting{Key: names[idx], Beside: beside}, pair.Value)
	}
}

func (run *scan) assignment(stmt *ast.AssignStmt) {
	if len(stmt.Lhs) != len(stmt.Rhs) {
		return
	}
	for idx, target := range stmt.Lhs {
		if member, ok := target.(*ast.SelectorExpr); ok {
			run.add(member.Sel.Pos(), syntax.Setting{Key: member.Sel.Name}, stmt.Rhs[idx])
		}
	}
}

func (run *scan) add(pos token.Pos, setting syntax.Setting, expr ast.Expr) {
	value, ok := constantText(expr)
	if !ok {
		return
	}
	setting.Line, setting.Value = run.fset.Position(pos).Line, value
	run.found = append(run.found, setting)
}

func constantText(expr ast.Expr) (string, bool) {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name, typed.Name == "true" || typed.Name == "false"
	case *ast.SelectorExpr:
		_, isPackage := typed.X.(*ast.Ident)
		return types.ExprString(typed), isPackage
	case *ast.BasicLit:
		if typed.Kind != token.STRING {
			return typed.Value, true
		}
		text, err := strconv.Unquote(typed.Value)
		return text, err == nil
	}
	return "", false
}
