package facts

import (
	"errors"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/comparisons"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/deadstatements"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/declarations"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/dictated"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/errortexts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/fingerprint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/holds"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/iftrees"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/jsxmarkup"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/nilguards"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/roles"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/scopes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/selfpairs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/settings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/shapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/signatures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/swallows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/twins"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/typeescapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/typeflows"
)

const (
	MaxTreeDepth = 50_000
	FamilyCaps   = calls.Caps | signatures.Caps | fingerprint.Caps | roles.Caps |
		declarations.Caps | comparisons.Caps | scopes.Caps | declarations.ConstantCaps | shapes.Caps |
		typeflows.Caps | typeescapes.Caps | errortexts.Caps | jsxmarkup.Caps |
		swallows.Caps | settings.Caps | nilguards.Caps | selfpairs.Caps | deadstatements.Caps |
		holds.Caps | twins.Caps
)

var errTooDeep = errors.New("syntax tree is nested too deeply")

type Options struct {
	Local          []string
	IsTest         bool
	ComponentScope bool
}

type nodeVisitor interface{ visit(node *ast.Node) }

type walker struct {
	functions *functionFacts
	visitors  []nodeVisitor
	depth     int
	stop      bool
	each      ast.Visitor
}

func Collect(root *ast.SourceFile, text string, options Options) (syntax.File, error) {
	src := newSource(text)
	node := root.AsNode()
	statements := node.Statements()
	functions := &functionFacts{source: src, isTest: options.IsTest}
	names := &nameFacts{
		source:   src,
		locals:   exportedLocals(statements),
		dictated: dictated.Collect(root),
	}
	elses := &elseFacts{source: src}
	errs := &errorFacts{source: src}
	imports := &importFacts{source: src, local: options.Local}
	imports.collect(statements)
	docs := &docFacts{source: src, factory: ast.NewNodeFactory(ast.NodeFactoryHooks{})}
	docs.docStatements(statements, "")
	if err := newWalker(
		functions,
		complexityFacts{functions},
		names,
		elses,
		errs,
	).run(node); err != nil {
		return syntax.File{}, err
	}
	fingerprint.Annotate(functions.nodes, functions.out)
	called := calls.Collect(root, text)
	file := syntax.File{
		Functions:      functions.out,
		Signatures:     signatures.Collect(root, text, functions.nodes, functions.out),
		Contracts:      signatures.Contracts(root, text),
		Calls:          called.Calls,
		Constructions:  called.Constructions,
		Refs:           called.Refs,
		Fields:         called.Fields,
		Comparisons:    comparisons.Collect(root, text),
		SelfPairs:      selfpairs.Collect(root, text),
		Holds:          holds.Collect(root, text),
		DeadStatements: deadstatements.Collect(root, text),
		Twins:          twins.Collect(root, text),
		ErrorTexts:     errortexts.Collect(root, text),
		Escapes:        called.Escapes,
		Blocks:         functions.blocks,
		Names:          names.out,
		Imports:        imports.out,
		DocSites:       docs.out,
		Elses:          elses.out,
		Ifs:            iftrees.Collect(root, text),
		Throws:         errs.throws,
		Catches:        errs.catches,
		NullResults:    errs.nulls,
		Swallows:       swallows.Collect(root, text),
		Settings:       settings.Collect(root, text),
		NilGuards:      nilguards.Collect(root, text),
		Scopes:         scopes.Collect(root, text),
		Shapes:         shapes.Collect(root, text),
		TypeFlows:      typeflows.Collect(root, text),
		TypeEscapes:    typeescapes.Collect(root, text),
		Markup: jsxmarkup.Collect(root.AsNode(), func(pos int) int {
			return src.lineAt(pos)
		}),
	}
	if len(imports.out) > 0 {
		file.ImportGroups = importGroupNames()
	}
	file.Constants = declarations.Constants(root, text, names.locals)
	// A test module runs top to bottom as a script, so its bindings are body locals.
	if !options.ComponentScope && !options.IsTest {
		file.Declarations = declarations.Collect(root, text, names.locals)
	}
	return file, nil
}

func newWalker(functions *functionFacts, visitors ...nodeVisitor) *walker {
	walk := &walker{functions: functions, visitors: visitors}
	walk.each = func(child *ast.Node) bool {
		walk.walk(child)
		return walk.stop
	}
	return walk
}

func (walk *walker) run(root *ast.Node) error {
	root.ForEachChild(walk.each)
	if walk.stop {
		return errTooDeep
	}
	return nil
}

func (walk *walker) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	if walk.depth >= MaxTreeDepth {
		walk.stop = true
		return
	}
	walk.depth++
	walk.visit(node)
	walk.depth--
}

func (walk *walker) visit(node *ast.Node) {
	if !walk.functions.enter(node) {
		return
	}
	for _, visitor := range walk.visitors {
		visitor.visit(node)
	}
	node.ForEachChild(walk.each)
	walk.functions.leave(node)
}
