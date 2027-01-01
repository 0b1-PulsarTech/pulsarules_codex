package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/bindings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/comparisons"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/deadstatements"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/declarations"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/errortexts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/fingerprint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/holds"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/iftrees"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/modules"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nilguards"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/scopes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/selfpairs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/settings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/shapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/signatures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/swallows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/twins"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/typeescapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/typeflows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/unorderedloops"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const Caps = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
	syntax.CapElseAfterExit | syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames |
	syntax.CapThrows | syntax.CapNameRoles | syntax.CapTypeDerived | docs.Caps | modules.Caps |
	calls.Caps | signatures.Caps | fingerprint.Caps | declarations.Caps | comparisons.Caps |
	scopes.Caps | declarations.ConstantCaps | shapes.Caps | typeflows.Caps | typeescapes.Caps |
	unorderedloops.Caps | errortexts.Caps | swallows.Caps | settings.Caps | nilguards.Caps |
	selfpairs.Caps | deadstatements.Caps | holds.Caps |
	twins.Caps

type collector struct {
	lang   *ts.Language
	source []byte
	path   string
	out    syntax.File
	frames []int
}

func Collect(root *ts.Node, lang *ts.Language, source []byte, path string) syntax.File {
	run := &collector{lang: lang, source: source, path: path}
	run.out.Language = language.Python
	run.visit(root)
	run.attachFamilies(root)
	return run.out
}

func (run *collector) attachFamilies(root *ts.Node) {
	qual := shapes.NewQualifier(root, run.lang, run.source, run.path)
	run.out.PackagePath = qual.PackagePath()
	run.out.Shapes = shapes.Collect(root, qual)
	run.out.TypeFlows = typeflows.Collect(root, qual)
	fingerprint.Annotate(root, run.lang, run.source, run.out.Functions)
	called := calls.Collect(root, run.lang, run.source)
	run.out.Calls, run.out.Refs, run.out.Fields = called.Calls, called.Refs, called.Fields
	run.out.Escapes = called.Escapes
	run.out.Bindings = bindings.Collect(root, run.lang, run.source)
	run.out.Signatures = signatures.Collect(root, run.lang, run.source, run.out.Functions)
	imported := modules.Collect(root, run.lang, run.source)
	run.out.Imports, run.out.ImportGroups = imported.Imports, imported.Groups
	run.out.NestedImports = imported.Nested
	run.out.DocSites = docs.Collect(root, run.lang, run.source)
	run.out.Declarations = declarations.Collect(root, run.lang, run.source)
	run.out.Constants = declarations.Constants(root, run.lang, run.source)
	run.out.Comparisons = comparisons.Collect(root, run.lang, run.source)
	run.out.SelfPairs = selfpairs.Collect(root, run.lang, run.source)
	run.out.Holds = holds.Collect(root, run.lang, run.source)
	run.out.DeadStatements = deadstatements.Collect(root, run.lang)
	run.out.Twins = twins.Collect(root, run.lang, run.source)
	run.out.ErrorTexts = errortexts.Collect(root, run.lang, run.source)
	run.out.Scopes = scopes.Collect(root, run.lang, run.source)
	run.out.TypeEscapes = typeescapes.Collect(root, run.lang, run.source)
	run.out.UnorderedLoops = unorderedloops.Collect(root, run.lang, run.source)
	run.out.Swallows = swallows.Collect(root, run.lang, run.source)
	run.out.Settings = settings.Collect(root, run.lang, run.source)
	run.out.NilGuards = nilguards.Collect(root, run.lang, run.source)
	run.out.Ifs = iftrees.Collect(root, run.lang)
}

func (run *collector) visit(node *ts.Node) {
	if node.IsError() || node.IsMissing() {
		run.out.Partial = append(run.out.Partial, run.span(node))
		run.recordSwallowed(node)
		return
	}
	kind := node.Type(run.lang)
	pushed := run.enter(kind, node)
	run.count(kind, node)
	run.note(kind, node)
	if !run.isLeaf(kind, node) {
		for idx := range node.ChildCount() {
			if child := node.Child(idx); child.IsNamed() || child.IsMissing() {
				run.visit(child)
			}
		}
	}
	if pushed {
		run.frames = run.frames[:len(run.frames)-1]
	}
}

func (run *collector) recordSwallowed(node *ts.Node) {
	const defKeyword = "def"
	for idx := range node.ChildCount() {
		child := node.Child(idx)
		switch {
		case run.kindOf(child) == kindFunction:
			run.record(kindFunction, child)
		case node.IsError() && run.kindOf(child) == defKeyword:
			line := run.line(child)
			run.out.Functions = append(run.out.Functions, syntax.Function{
				Kind: syntax.FuncFunction, Line: line, BodyStart: line, BodyEnd: line,
				Complexity: 1,
			})
		}
		run.recordSwallowed(child)
	}
}

func (run *collector) isLeaf(kind string, node *ts.Node) bool {
	isNamedValue := kind == kindAssignment && run.isConstant(node) && !run.isLogicValue(node)
	return kind == kindType || isNamedValue
}

func (run *collector) note(kind string, node *ts.Node) {
	switch kind {
	case kindIf:
		run.addElses(node)
	case kindInteger, kindFloat:
		run.addNumber(node)
	case kindClass:
		run.addType(node)
	case kindRaise:
		run.addThrow(node)
	case kindExcept:
		run.addCatch(node)
	case kindFor:
		run.addLoopVariable(node)
	case kindAssignment:
		run.addAssignment(node)
	case "type_alias_statement":
		run.addTypeAlias(node)
	}
}

func (run *collector) span(node *ts.Node) syntax.Span {
	return syntax.Span{Line: run.line(node), EndLine: run.endLine(node)}
}

func (run *collector) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *collector) endLine(node *ts.Node) int {
	end := node.EndPoint()
	row := int(end.Row) + 1
	if end.Column == 0 && row > run.line(node) {
		row--
	}
	return row
}

func (run *collector) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}

func (run *collector) field(node *ts.Node, name string) *ts.Node {
	return node.ChildByFieldName(name, run.lang)
}
