package unorderedloops

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
)

func anyCall(string) bool { return true }

func sizeOrSorted(callee string) bool { return callee == "len" || callee == "sorted" }

func (scope *frame) calleeName(callee *ts.Node) string {
	if callee == nil {
		return ""
	}
	if scope.kind(callee) == "attribute" {
		return scope.text(scope.field(callee, "attribute"))
	}
	return scope.text(callee)
}

func (run *flowScan) mentions(node *ts.Node, skip func(callee string) bool) bool {
	switch run.kind(node) {
	case "call":
		if skip(run.calleeName(run.field(node, "function"))) {
			return false
		}
	case "attribute":
		return run.text(node) == run.target || run.mentions(run.field(node, "object"), skip)
	case "identifier":
		return run.text(node) == run.target
	case "keyword_argument":
		return run.mentions(run.field(node, "value"), skip)
	}
	for _, child := range nodes.Named(node) {
		if run.mentions(child, skip) {
			return true
		}
	}
	return false
}

func isJoin(name string) bool { return name == "join" }

func isWrite(name string) bool {
	switch name {
	case "write", "writelines", "print", "pprint", "dump", "dumps", "writerow", "writerows",
		"send", "sendall":
		return true
	}
	return false
}
