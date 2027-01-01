package calls

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type binding struct{ module, member string }

func (run *scan) bind(statements []*ast.Node) {
	for _, stmt := range statements {
		switch stmt.Kind {
		case ast.KindImportDeclaration:
			run.bindDeclaration(stmt)
		case ast.KindImportEqualsDeclaration:
			reference := stmt.AsImportEqualsDeclaration().ModuleReference
			if reference != nil && reference.Kind == ast.KindExternalModuleReference {
				run.bound[stmt.Name().Text()] = binding{module: reference.Expression().Text()}
			}
		}
	}
}

func (run *scan) bindDeclaration(stmt *ast.Node) {
	clause := stmt.ImportClause()
	spec := stmt.ModuleSpecifier()
	if clause == nil || spec == nil || spec.Kind != ast.KindStringLiteral {
		return
	}
	module := spec.Text()
	if name := clause.Name(); name != nil {
		run.bound[name.Text()] = binding{module: module}
	}
	named := clause.AsImportClause().NamedBindings
	if named == nil {
		return
	}
	if named.Kind == ast.KindNamespaceImport {
		run.bound[named.Name().Text()] = binding{module: module}
		return
	}
	for _, element := range named.AsNamedImports().Elements.Nodes {
		member := element.Name().Text()
		if original := element.PropertyName(); original != nil {
			member = original.Text()
		}
		run.bound[element.Name().Text()] = binding{module: module, member: member}
	}
}

func (run *scan) resolve(chain []string) (pkg, name string, ok bool) {
	bound, found := run.bound[chain[0]]
	if !found {
		return "", "", false
	}
	path := chain[1:]
	if bound.member != "" {
		path = append([]string{bound.member}, path...)
	}
	if len(path) == 0 {
		return "", "", false
	}
	return bound.module, strings.Join(path, "."), true
}

func NewCallee(root *ast.SourceFile) func(*ast.Node) syntax.Call {
	run := &scan{bound: map[string]binding{}}
	run.bind(root.AsNode().Statements())
	return func(node *ast.Node) (built syntax.Call) {
		built.Package, built.Name, built.Receiver = run.callee(node.Expression())
		if built.Name == "" {
			built.Via = pathOf(node.Expression())
		}
		return built
	}
}
