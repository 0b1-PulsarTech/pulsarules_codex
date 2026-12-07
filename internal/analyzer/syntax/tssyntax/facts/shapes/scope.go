package shapes

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

type binding struct{ spec, name string }

type Scope struct {
	text     string
	lines    tsparse.Lines
	imports  map[string]binding
	declared map[string]bool
	skip     map[string]bool
}

func NewScope(statements []*ast.Node, text string) *Scope {
	scope := &Scope{
		text: text, lines: tsparse.NewLines(text), imports: map[string]binding{},
		declared: map[string]bool{}, skip: map[string]bool{},
	}
	for _, stmt := range statements {
		scope.record(stmt)
	}
	return scope
}

func (scope *Scope) record(stmt *ast.Node) {
	switch stmt.Kind {
	case ast.KindImportDeclaration:
		scope.recordImport(stmt.AsImportDeclaration())
	case ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration, ast.KindClassDeclaration,
		ast.KindEnumDeclaration:
		if name := stmt.Name(); name != nil {
			scope.declared[name.Text()] = true
		}
	}
}

func (scope *Scope) recordImport(decl *ast.ImportDeclaration) {
	spec, clause := decl.ModuleSpecifier, decl.ImportClause
	if spec == nil || clause == nil || spec.Kind != ast.KindStringLiteral {
		return
	}
	module := spec.Text()
	imported := clause.AsImportClause()
	if name := imported.Name(); name != nil {
		scope.imports[name.Text()] = binding{module, name.Text()}
	}
	bindings := imported.NamedBindings
	switch {
	case bindings == nil:
	case bindings.Kind == ast.KindNamespaceImport:
		scope.imports[bindings.Name().Text()] = binding{spec: module}
	case bindings.Kind == ast.KindNamedImports:
		for _, element := range bindings.AsNamedImports().Elements.Nodes {
			local := element.Name().Text()
			exported := local
			if prop := element.AsImportSpecifier().PropertyName; prop != nil {
				exported = prop.Text()
			}
			scope.imports[local] = binding{module, exported}
		}
	}
}

func (scope *Scope) With(params []*ast.Node) *Scope {
	if len(params) == 0 {
		return scope
	}
	scoped := *scope
	scoped.skip = make(map[string]bool, len(scope.skip)+len(params))
	for name := range scope.skip {
		scoped.skip[name] = true
	}
	for _, param := range params {
		scoped.skip[param.Name().Text()] = true
	}
	return &scoped
}

func (scope *Scope) Line(node *ast.Node) int {
	return scope.lines.Of(scanner.SkipTrivia(scope.text, node.Pos()))
}

func (scope *Scope) EndLine(node *ast.Node) int { return scope.lines.Of(node.End()) }

func (scope *Scope) Text(node *ast.Node) string {
	raw := scope.text[scanner.SkipTrivia(scope.text, node.Pos()):node.End()]
	return strings.Join(strings.Fields(raw), " ")
}
