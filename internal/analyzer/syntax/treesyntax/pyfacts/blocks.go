package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *collector) addBlocks(body *ts.Node) { run.statements(body, 0) }

func (run *collector) statements(block *ts.Node, depth int) {
	for _, stmt := range run.statementsOf(block) {
		switch run.kindOf(stmt) {
		case kindIf, kindFor, kindWhile, kindWith, kindTry:
			run.compound(stmt, depth)
		case kindMatch:
			run.matchBlocks(stmt, depth)
		}
	}
}

func (run *collector) compound(node *ts.Node, depth int) {
	run.bodies(node, depth)
	for idx := range node.NamedChildCount() {
		clause := node.NamedChild(idx)
		if run.isClause(run.kindOf(clause)) {
			run.bodies(clause, depth)
		}
	}
}

func (run *collector) bodies(node *ts.Node, depth int) {
	line := run.line(node)
	for _, block := range run.blocksOf(node) {
		run.out.Blocks = append(run.out.Blocks, syntax.Block{Line: line, Depth: depth + 1})
		run.statements(block, depth+1)
	}
}

func (run *collector) matchBlocks(node *ts.Node, depth int) {
	line := run.line(node)
	for _, cases := range run.blocksOf(node) {
		run.out.Blocks = append(run.out.Blocks, syntax.Block{Line: line, Depth: depth + 1})
		for _, clause := range run.statementsOf(cases) {
			for _, body := range run.blocksOf(clause) {
				run.statements(body, depth+1)
			}
		}
	}
}

func (run *collector) isClause(kind string) bool {
	switch kind {
	case kindElif, kindElse, kindExcept, kindFinally:
		return true
	}
	return false
}

func (run *collector) blocksOf(node *ts.Node) []*ts.Node {
	var found []*ts.Node
	for idx := range node.NamedChildCount() {
		if child := node.NamedChild(idx); child.Type(run.lang) == kindBlock {
			found = append(found, child)
		}
	}
	return found
}

func (run *collector) statementsOf(block *ts.Node) []*ts.Node {
	statements := make([]*ts.Node, 0, block.NamedChildCount())
	for idx := range block.NamedChildCount() {
		statements = append(statements, block.NamedChild(idx))
	}
	return statements
}
