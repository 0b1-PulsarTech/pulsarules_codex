package pyfacts

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *collector) count(kind string, node *ts.Node) {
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
