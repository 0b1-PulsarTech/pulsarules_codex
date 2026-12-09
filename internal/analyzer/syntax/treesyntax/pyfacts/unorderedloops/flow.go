package unorderedloops

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type escape struct {
	pos    uint32
	line   int
	kind   syntax.LeakKind
	detail string
}

type flowScan struct {
	*frame
	target string
	after  uint32
	leaks  []escape
	sorts  []uint32
}

func (scope *frame) flow(loop *ts.Node, target string) syntax.LoopAppend {
	run := &flowScan{frame: scope, target: target, after: loop.EndByte()}
	run.visit(scope.body)
	built := syntax.LoopAppend{Target: target, Line: scope.line(loop)}
	var first *escape
	for idx, leak := range run.leaks {
		if first == nil || leak.pos < first.pos {
			first = &run.leaks[idx]
		}
	}
	if first != nil {
		built.Leak, built.LeakDetail, built.LeakLine = first.kind, first.detail, first.line
	}
	for _, at := range run.sorts {
		built.Sorted = built.Sorted || first == nil || at < first.pos
	}
	return built
}

func (run *flowScan) visit(node *ts.Node) {
	if run.isNested(node) {
		return
	}
	if node.StartByte() >= run.after {
		run.inspect(node)
	}
	for idx := range node.NamedChildCount() {
		run.visit(node.NamedChild(idx))
	}
}

func (run *flowScan) inspect(node *ts.Node) {
	switch run.kind(node) {
	case "return_statement":
		run.leakIf(node, "return", syntax.LeakReturn, anyCall)
	case "yield":
		run.leakIf(node, "yield", syntax.LeakReturn, anyCall)
	case "call":
		run.call(node)
	case "assignment":
		left, right := run.field(node, "left"), run.field(node, "right")
		if run.keyOf(left) == run.target && right != nil && run.sortsTarget(right) {
			run.sorts = append(run.sorts, node.StartByte())
		}
	case "for_statement":
		run.rangedWrite(node)
	}
}

func (run *flowScan) call(call *ts.Node) {
	callee := run.field(call, "function")
	name := run.calleeName(callee)
	args := run.field(call, "arguments")
	switch {
	case name == "sort" && run.kind(callee) == "attribute" &&
		run.keyOf(run.field(callee, "object")) == run.target:
		run.sorts = append(run.sorts, call.StartByte())
	case args != nil && isJoin(name) && run.mentions(args, sizeOrSorted):
		run.add(call, run.text(callee), syntax.LeakJoin)
	case args != nil && isWrite(name) && run.mentions(args, sizeOrSorted):
		run.add(call, run.text(callee), syntax.LeakWrite)
	}
}

func (run *flowScan) rangedWrite(loop *ts.Node) {
	ranged, body := run.field(loop, "right"), run.field(loop, "body")
	if ranged == nil || body == nil || run.text(ranged) != run.target {
		return
	}
	var walk func(node *ts.Node)
	walk = func(node *ts.Node) {
		if run.kind(node) == "call" && isWrite(run.calleeName(run.field(node, "function"))) {
			run.leaks = append(run.leaks, escape{
				pos: loop.StartByte(), line: run.line(loop), kind: syntax.LeakWrite,
				detail: run.text(run.field(node, "function")),
			})
		}
		for idx := range node.NamedChildCount() {
			walk(node.NamedChild(idx))
		}
	}
	walk(body)
}

func (run *flowScan) leakIf(
	node *ts.Node, detail string, kind syntax.LeakKind, skip func(string) bool,
) {
	if run.mentions(node, skip) {
		run.add(node, detail, kind)
	}
}

func (run *flowScan) add(node *ts.Node, detail string, kind syntax.LeakKind) {
	run.leaks = append(run.leaks, escape{
		pos: node.StartByte(), line: run.line(node), kind: kind, detail: detail,
	})
}

func (run *flowScan) sortsTarget(node *ts.Node) bool {
	if run.kind(node) == "call" && run.calleeName(run.field(node, "function")) == "sorted" &&
		run.mentions(node, func(string) bool { return false }) {
		return true
	}
	return slices.ContainsFunc(namedChildren(node), run.sortsTarget)
}

func namedChildren(node *ts.Node) []*ts.Node {
	children := make([]*ts.Node, 0, node.NamedChildCount())
	for idx := range node.NamedChildCount() {
		children = append(children, node.NamedChild(idx))
	}
	return children
}
