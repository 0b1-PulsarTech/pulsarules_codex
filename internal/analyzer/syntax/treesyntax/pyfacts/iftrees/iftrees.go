package iftrees

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type scan struct {
	lang  *ts.Language
	found []syntax.IfTree
}

func Collect(root *ts.Node, lang *ts.Language) []syntax.IfTree {
	run := &scan{lang: lang}
	run.search(root)
	return run.found
}

func (run *scan) search(node *ts.Node) {
	if node.Type(run.lang) == "function_definition" {
		run.inFunction(node)
		return
	}
	for idx := range node.NamedChildCount() {
		run.search(node.NamedChild(idx))
	}
}

func (run *scan) inFunction(node *ts.Node) {
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(run.lang) != "if_statement" {
			run.inFunction(child)
			continue
		}
		tree := syntax.IfTree{Line: int(child.StartPoint().Row) + 1}
		run.grow(&tree, child, 0)
		run.found = append(run.found, tree)
	}
}

func (run *scan) grow(tree *syntax.IfTree, node *ts.Node, depth int) {
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		switch child.Type(run.lang) {
		case "block":
			run.nested(tree, child, depth+1)
		case "elif_clause", "else_clause":
			tree.ElseArms++
			// An arm's block sits one if arm deeper than the if that owns it.
			run.grow(tree, child, depth)
		}
	}
}

func (run *scan) nested(tree *syntax.IfTree, node *ts.Node, depth int) {
	if node.Type(run.lang) == "if_statement" {
		tree.NestedDepths = append(tree.NestedDepths, depth)
		run.grow(tree, node, depth)
		return
	}
	for idx := range node.NamedChildCount() {
		run.nested(tree, node.NamedChild(idx), depth)
	}
}
