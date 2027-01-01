package holds

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/holdstate"
)

func (run *scan) use(node *ts.Node) {
	const fieldName = "name"

	child, depth := node, len(run.stack)-1
	for depth >= 0 && run.stack[depth].Type(run.lang) == kindParen {
		child, depth = run.stack[depth], depth-1
	}
	parent := run.stack[depth]
	kind := parent.Type(run.lang)
	// The member of an attribute and the label of a keyword argument only spell the name.
	if kind == "attribute" && !run.isField(parent, child, "object") ||
		kind == "keyword_argument" && run.isField(parent, child, fieldName) ||
		kind == kindAssignment && run.isField(parent, child, fieldLeft) {
		return
	}
	name := node.Text(run.source)
	// A use from an inner scope hands the value of an outer name to that scope.
	for _, outer := range run.frames[:len(run.frames)-1] {
		holdstate.Of(outer.locals, name).Drop()
	}
	state := holdstate.Of(run.frames[len(run.frames)-1].locals, name)
	switch kind {
	case "attribute":
		member := parent.ChildByFieldName("attribute", run.lang).Text(run.source)
		above := run.stack[depth-1]
		if above.Type(run.lang) == kindCall && run.isField(above, parent, "function") {
			state.Use(member)
			return
		}
		state.Take(member)
	case "argument_list":
		state.Give(run.calleeAbove(depth))
	case "keyword_argument":
		label := parent.ChildByFieldName(fieldName, run.lang).Text(run.source)
		state.Give(suffixed(run.calleeAbove(depth-1), "#"+label))
	default:
		run.read(state, parent, child)
	}
}

func (run *scan) read(state *holdstate.State, parent, child *ts.Node) {
	switch parent.Type(run.lang) {
	case "for_statement":
		if !run.isField(parent, child, fieldRight) {
			state.Drop()
		}
		state.Use("@iter")
	case "comparison_operator":
		if !run.isIdentity(parent) {
			state.Drop()
		}
	default:
		state.Drop()
	}
}

func (run *scan) calleeAbove(depth int) string {
	// The argument list sits at depth, so the call that owns it is one above.
	if depth > 0 && run.stack[depth-1].Type(run.lang) == kindCall {
		return run.callee(run.stack[depth-1]).CalleePath()
	}
	return ""
}

func suffixed(path, suffix string) string {
	if path == "" {
		return ""
	}
	return path + suffix
}

func (run *scan) isField(parent, child *ts.Node, field string) bool {
	named := parent.ChildByFieldName(field, run.lang)
	return named != nil && named.StartByte() == child.StartByte() &&
		named.EndByte() == child.EndByte()
}

func (run *scan) isIdentity(node *ts.Node) bool {
	for idx := range node.ChildCount() {
		child := node.Child(idx)
		if child.IsNamed() {
			continue
		}
		// An identity test reads nothing of the value, and a membership test reads all of it.
		switch child.Type(run.lang) {
		case "==", "!=", "is", "not", "is not":
		default:
			return false
		}
	}
	return true
}
