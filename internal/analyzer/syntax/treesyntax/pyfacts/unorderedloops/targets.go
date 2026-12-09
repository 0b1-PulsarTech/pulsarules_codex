package unorderedloops

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (scope *frame) appendTargets(loop *ts.Node) []string {
	body := scope.field(loop, "body")
	if body == nil {
		return nil
	}
	inside := map[string]bool{}
	scope.declared(body, inside)
	var targets []string
	scope.collectAppends(body, []*ts.Node{body}, func(target string, chain []*ts.Node) {
		root, _, _ := strings.Cut(target, ".")
		if !inside[root] && !slices.Contains(targets, target) && !scope.leavesAfter(chain) {
			targets = append(targets, target)
		}
	})
	return targets
}

func (scope *frame) declared(node *ts.Node, names map[string]bool) {
	if scope.isNested(node) {
		return
	}
	if scope.kind(node) == "assignment" {
		if left := scope.field(node, "left"); left != nil && scope.kind(left) == "identifier" {
			names[scope.text(left)] = true
		}
	}
	for idx := range node.NamedChildCount() {
		scope.declared(node.NamedChild(idx), names)
	}
}

func (scope *frame) collectAppends(
	node *ts.Node, chain []*ts.Node, found func(target string, chain []*ts.Node),
) {
	if scope.isNested(node) {
		return
	}
	if target := scope.appended(node); target != "" {
		found(target, chain)
	}
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		scope.collectAppends(child, append(slices.Clone(chain), child), found)
	}
}

func (scope *frame) appended(node *ts.Node) string {
	switch scope.kind(node) {
	case "call":
		return scope.appendCall(node)
	case "augmented_assignment":
		return scope.plusEquals(node)
	}
	return ""
}

func (scope *frame) appendCall(call *ts.Node) string {
	callee := scope.field(call, "function")
	if callee == nil || scope.kind(callee) != "attribute" {
		return ""
	}
	switch scope.text(scope.field(callee, "attribute")) {
	case "append", "extend", "insert":
		return scope.keyOf(scope.field(callee, "object"))
	}
	return ""
}

func (scope *frame) plusEquals(node *ts.Node) string {
	if scope.text(scope.field(node, "operator")) != "+=" {
		return ""
	}
	switch scope.kind(scope.field(node, "right")) {
	case "list", "tuple", "list_comprehension":
		return scope.keyOf(scope.field(node, "left"))
	}
	return ""
}

func (scope *frame) leavesAfter(chain []*ts.Node) bool {
	nested := false
	for idx := 0; idx+1 < len(chain); idx++ {
		parent, child := chain[idx], chain[idx+1]
		if idx > 0 && scope.isLoop(parent) {
			nested = true
		}
		if scope.kind(parent) != "block" {
			continue
		}
		for pos := range parent.NamedChildCount() {
			sibling := parent.NamedChild(pos)
			if sibling.StartByte() >= child.EndByte() && scope.leaves(sibling, nested) {
				return true
			}
		}
	}
	return false
}

func (scope *frame) isLoop(node *ts.Node) bool {
	kind := scope.kind(node)
	return kind == "for_statement" || kind == "while_statement"
}

func (scope *frame) leaves(stmt *ts.Node, nested bool) bool {
	switch scope.kind(stmt) {
	case "return_statement", "raise_statement":
		return true
	case "break_statement":
		return !nested
	}
	return false
}
