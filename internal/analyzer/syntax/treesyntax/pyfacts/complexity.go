package pyfacts

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *collector) count(kind string, node *ts.Node) {
	run.readBranch(kind, node)
	if !run.isBranch(kind, node) {
		return
	}
	for _, frame := range slices.Backward(run.frames) {
		fn := &run.out.Functions[frame]
		fn.Complexity++
		if !fn.Nested {
			return
		}
	}
}

func (run *collector) isBranch(kind string, node *ts.Node) bool {
	switch kind {
	case kindIf, kindElif, kindFor, kindWhile, kindExcept, kindTernary,
		kindBoolOp, kindForIn, kindIfClause:
		return true
	case kindCase:
		return !run.isWildcard(node)
	}
	return false
}

func (run *collector) isWildcard(node *ts.Node) bool {
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if run.kindOf(child) == kindCasePattern {
			return run.text(child) == "_"
		}
	}
	return false
}

func (run *collector) readBranch(kind string, node *ts.Node) {
	condition := run.conditionOf(kind, node)
	if condition == nil {
		return
	}
	read := map[string]bool{}
	run.identNames(condition, read)
	for _, frame := range run.frames {
		flags := run.out.Functions[frame].Flags
		for idx := range flags {
			flags[idx].Branch = flags[idx].Branch || read[flags[idx].Name]
		}
	}
}

func (run *collector) conditionOf(kind string, node *ts.Node) *ts.Node {
	switch kind {
	case kindIf, kindElif:
		return run.field(node, "condition")
	case kindMatch:
		return run.field(node, "subject")
	case kindTernary:
		return node.NamedChild(1)
	}
	return nil
}

func (run *collector) identNames(node *ts.Node, into map[string]bool) {
	switch run.kindOf(node) {
	case kindIdentifier:
		into[run.text(node)] = true
		return
	case "attribute":
		run.identNames(run.field(node, "object"), into)
		return
	case kindCall:
		run.identNames(run.field(node, fieldFunction), into)
		return
	}
	for idx := range node.NamedChildCount() {
		run.identNames(node.NamedChild(idx), into)
	}
}
