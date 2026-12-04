package declarations

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapDeclarations

type collector struct {
	text     string
	lines    tsparse.Lines
	exported map[string]bool
	facts    []syntax.Declaration
	private  map[string]int
	owners   map[string]bool
}

func Collect(root *ast.SourceFile, text string, exported map[string]bool) []syntax.Declaration {
	run := &collector{
		text: text, lines: tsparse.NewLines(text), exported: exported,
		private: map[string]int{}, owners: map[string]bool{},
	}
	top := root.AsNode()
	for _, stmt := range top.Statements() {
		if stmt.Kind == ast.KindVariableStatement && !isAmbient(stmt) {
			run.statement(stmt)
		}
	}
	if len(run.private) > 0 {
		newUses(run).walk(top)
	}
	return run.facts
}

func isAmbient(stmt *ast.Node) bool {
	return ast.HasSyntacticModifier(stmt, ast.ModifierFlagsAmbient)
}

func (run *collector) statement(stmt *ast.Node) {
	list := stmt.AsVariableStatement().DeclarationList
	for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
		name := decl.Name()
		if name == nil || name.Kind != ast.KindIdentifier {
			continue
		}
		init := unwrap(decl.Initializer())
		if isFunction(init) {
			run.owners[name.Text()] = true
			continue
		}
		run.add(stmt, decl)
	}
}

func bindingKind(list *ast.Node) string {
	if list.Flags&ast.NodeFlagsConst != 0 {
		return "const"
	}
	return "var"
}

func (run *collector) add(stmt, decl *ast.Node) {
	name := decl.Name().Text()
	binding := bindingKind(stmt.AsVariableStatement().DeclarationList)
	public := ast.HasSyntacticModifier(stmt, ast.ModifierFlagsExport)
	fact := syntax.Declaration{
		Name:    name,
		Kind:    binding,
		Init:    initKind(unwrap(decl.Initializer())),
		Ctor:    calleeOf(unwrap(decl.Initializer())),
		Line:    run.lines.Of(scanner.SkipTrivia(run.text, decl.Name().Pos())),
		Private: !public && !run.exported[name],
	}
	// A const binding only fixes the name; a mutable value behind it is state, as in a Go var.
	if binding == "const" && (fact.Init == "call" || fact.Init == "composite") {
		fact.Kind = "final"
	}
	if typed := decl.Type(); typed != nil {
		fact.Type = run.text[scanner.SkipTrivia(run.text, typed.Pos()):typed.End()]
	}
	if fact.Private {
		run.private[name] = len(run.facts)
	}
	run.facts = append(run.facts, fact)
}
