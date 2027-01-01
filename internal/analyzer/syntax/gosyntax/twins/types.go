package twins

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type typeTable map[string]string

func typesOf(current *scope) typeTable {
	table := typeTable{}
	table.fields(current.receiver)
	table.fields(current.signature.Params)
	table.fields(current.signature.Results)
	results := typeTable{}
	results.fields(current.signature.Results)
	inMemory := map[string]bool{}
	ast.Inspect(current.body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncLit:
			collectNames(typed.Body, inMemory)
			return false
		case *ast.DeferStmt:
			// A deferred recover returns whatever a named result held when the code panicked.
			for name := range results {
				inMemory[name] = true
			}
		case *ast.UnaryExpr:
			if ident, ok := typed.X.(*ast.Ident); ok && typed.Op == token.AND {
				inMemory[ident.Name] = true
			}
		default:
			table.declaration(node)
		}
		return true
	})
	for name := range inMemory {
		delete(table, name)
	}
	return table
}

func collectNames(node ast.Node, names map[string]bool) {
	ast.Inspect(node, func(child ast.Node) bool {
		switch typed := child.(type) {
		case *ast.SelectorExpr:
			collectNames(typed.X, names)
			return false
		case *ast.Ident:
			names[typed.Name] = true
		}
		return true
	})
}

func (table typeTable) declaration(node ast.Node) {
	switch typed := node.(type) {
	case *ast.ValueSpec:
		table.spec(typed)
	case *ast.AssignStmt:
		table.define(typed)
	case *ast.RangeStmt:
		if typed.Tok == token.DEFINE {
			table.add(typed.Key, "")
			table.add(typed.Value, "")
		}
	}
}

func (table typeTable) fields(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		for _, name := range field.Names {
			table.add(name, types.ExprString(field.Type))
		}
	}
}

func (table typeTable) spec(spec *ast.ValueSpec) {
	written := ""
	if spec.Type != nil {
		written = types.ExprString(spec.Type)
	}
	for idx, name := range spec.Names {
		if written == "" && idx < len(spec.Values) {
			table.add(name, valueType(spec.Values[idx]))
			continue
		}
		table.add(name, written)
	}
}

func (table typeTable) define(assign *ast.AssignStmt) {
	if assign.Tok != token.DEFINE {
		return
	}
	for idx, target := range assign.Lhs {
		written := ""
		if len(assign.Lhs) == len(assign.Rhs) {
			written = valueType(assign.Rhs[idx])
		}
		table.add(target, written)
	}
}

func (table typeTable) add(target ast.Expr, written string) {
	ident, ok := target.(*ast.Ident)
	if !ok || ident.Name == "_" {
		return
	}
	if before, declared := table[ident.Name]; declared && before != written {
		written = ""
	}
	table[ident.Name] = written
}

func valueType(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.BasicLit:
		return literalType(typed.Kind)
	case *ast.Ident:
		if typed.Name == "true" || typed.Name == "false" {
			return "bool"
		}
	case *ast.CompositeLit:
		return types.ExprString(typed.Type)
	case *ast.UnaryExpr:
		if lit, ok := typed.X.(*ast.CompositeLit); ok && typed.Op == token.AND {
			return "*" + types.ExprString(lit.Type)
		}
	case *ast.CallExpr:
		if callee, ok := typed.Fun.(*ast.Ident); ok && callee.Name == "make" &&
			len(typed.Args) > 0 {
			return types.ExprString(typed.Args[0])
		}
	}
	return ""
}

func literalType(kind token.Token) string {
	switch kind {
	case token.STRING:
		return "string"
	case token.INT:
		return "int"
	case token.FLOAT:
		return "float64"
	default:
		return ""
	}
}

func mentioned(table typeTable, twin syntax.Twin) map[string]string {
	kept := map[string]string{}
	var visit func(parts []syntax.Part)
	visit = func(parts []syntax.Part) {
		for _, part := range parts {
			name, _, _ := strings.Cut(part.Text, ".")
			if written, ok := table[name]; ok && part.Kind == syntax.PartName {
				kept[name] = written
			}
			visit(part.Parts)
		}
	}
	visit(twin.Then)
	visit(twin.Else)
	if len(kept) == 0 {
		return nil
	}
	return kept
}
