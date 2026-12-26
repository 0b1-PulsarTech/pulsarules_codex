package declarations

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/declledger"
)

const Caps = syntax.CapDeclarations

const (
	kindAssignment = "assignment"
	kindIdentifier = "identifier"
	kindCall       = "call"
	fieldLeft      = "left"
	fieldRight     = "right"
)

type scan struct {
	lang   *ts.Language
	source []byte
	ledger *declledger.Ledger
	public map[string]bool
	global map[string]bool
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Declaration {
	run := &scan{
		lang: lang, source: source, ledger: declledger.New(), global: map[string]bool{},
	}
	run.rebound(root, run.global)
	assigned := run.assigned(root)
	for _, node := range assigned {
		run.add(node)
	}
	if run.ledger.HasPrivate() {
		newUses(run).walk(root)
	}
	return run.ledger.Facts()
}

func (run *scan) assigned(root *ts.Node) []*ts.Node {
	var found []*ts.Node
	for idx := range root.NamedChildCount() {
		if node := run.assignment(root.NamedChild(idx)); node != nil {
			found = append(found, node)
		}
	}
	run.public = run.allList(found)
	return found
}

func (run *scan) isPrivate(name string) bool {
	return strings.HasPrefix(name, "_") || (run.public != nil && !run.public[name])
}

func (run *scan) assignment(stmt *ts.Node) *ts.Node {
	const kindStatement = "expression_statement"
	if stmt.Type(run.lang) == kindStatement && stmt.NamedChildCount() == 1 {
		stmt = stmt.NamedChild(0)
	}
	if stmt.Type(run.lang) != kindAssignment {
		return nil
	}
	target := stmt.ChildByFieldName(fieldLeft, run.lang)
	if target == nil || target.Type(run.lang) != kindIdentifier {
		return nil
	}
	return stmt
}

func (run *scan) add(node *ts.Node) {
	target := node.ChildByFieldName(fieldLeft, run.lang)
	name := target.Text(run.source)
	value := node.ChildByFieldName(fieldRight, run.lang)
	if run.isFunction(value) {
		run.ledger.AddOwner(name)
		return
	}
	annotation := run.text(node.ChildByFieldName("type", run.lang))
	if isDunder(name) || annotation == "TypeAlias" || run.declaresType(value) {
		return
	}
	fact := syntax.Declaration{
		Name: name, Type: annotation, Init: run.initKind(value),
		Line:    int(target.StartPoint().Row) + 1,
		Private: run.isPrivate(name),
	}
	fact.Kind = declKind(name, fact.Init)
	if fact.Init == kindCall {
		fact.Ctor = run.callee(value)
	}
	if run.global[name] {
		// A function that rebinds the name makes it state, whatever its casing or first value.
		fact.Kind, fact.Ctor = "var", ""
	}
	run.ledger.Add(fact)
}

func declKind(name, init string) string {
	if !isScreaming(name) {
		return "var"
	}
	if init == "call" || init == "composite" {
		return "final"
	}
	return "const"
}

func isDunder(name string) bool {
	const mark = "__"
	return len(name) > len(mark+mark) && strings.HasPrefix(name, mark) &&
		strings.HasSuffix(name, mark)
}

func isScreaming(name string) bool {
	trimmed := strings.TrimLeft(name, "_")
	return trimmed != "" && strings.ToUpper(trimmed) == trimmed &&
		strings.ToLower(trimmed) != trimmed
}

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}
