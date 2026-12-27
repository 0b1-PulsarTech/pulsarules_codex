package deadstatements

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
)

const Caps = syntax.CapDeadStatements

type scan struct {
	lang  *ts.Language
	found []syntax.DeadStatement
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.DeadStatement {
	run := &scan{lang: lang}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	if node == nil {
		return
	}
	kind := run.kind(node)
	if kind == "comment" {
		return
	}
	if kind == "block" || kind == "module" {
		run.block(node)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) block(node *ts.Node) {
	statements := nodes.Named(node)
	exitIndex := -1
	var exit syntax.Exit
	for index, stmt := range statements {
		if run.kind(stmt) == "comment" {
			continue
		}
		leaving, ok := Leaving(run.kind(stmt))
		if !ok {
			continue
		}
		exitIndex = index
		exit = leaving
		exit.Line = int(stmt.StartPoint().Row) + 1
		break
	}
	if exitIndex < 0 {
		return
	}
	dead := run.firstDead(statements[exitIndex+1:])
	if dead == nil {
		return
	}
	run.found = append(run.found, syntax.DeadStatement{
		Line: int(dead.StartPoint().Row) + 1,
		Exit: exit,
	})
}

func (run *scan) firstDead(statements []*ts.Node) *ts.Node {
	var dead *ts.Node
	for _, stmt := range statements {
		if run.kind(stmt) == "comment" {
			continue
		}
		if Yields(stmt, run.lang) {
			return nil
		}
		if dead == nil {
			dead = stmt
		}
	}
	return dead
}

func (run *scan) kind(node *ts.Node) string {
	return node.Type(run.lang)
}

func Leaving(kind string) (syntax.Exit, bool) {
	switch kind {
	case "return_statement":
		return syntax.Exit{Kind: syntax.ExitReturn, Token: "return"}, true
	case "raise_statement":
		return syntax.Exit{Kind: syntax.ExitPanic, Token: "raise"}, true
	case "break_statement":
		return syntax.Exit{Kind: syntax.ExitBranch, Token: "break"}, true
	case "continue_statement":
		return syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"}, true
	}
	return syntax.Exit{}, false
}

func Yields(node *ts.Node, lang *ts.Language) bool {
	switch node.Type(lang) {
	case "yield":
		return true
	case "function_definition", "lambda":
		return false
	}
	for idx := range node.NamedChildCount() {
		if Yields(node.NamedChild(idx), lang) {
			return true
		}
	}
	return false
}
