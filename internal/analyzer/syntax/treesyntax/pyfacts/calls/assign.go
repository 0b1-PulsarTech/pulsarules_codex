package calls

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) assignLeft(call *ts.Node) *ts.Node {
	const kindAssignment = "assignment"
	parent := call.Parent()
	if parent == nil || parent.Type(run.lang) != kindAssignment {
		return nil
	}
	left := parent.ChildByFieldName("left", run.lang)
	right := parent.ChildByFieldName("right", run.lang)
	if left == nil || right == nil || right.StartByte() != call.StartByte() ||
		right.EndByte() != call.EndByte() {
		return nil
	}
	return left
}

func (run *scan) assignTarget(call *ts.Node) string {
	left := run.assignLeft(call)
	if left == nil || left.Type(run.lang) != kindIdent {
		return ""
	}
	return run.text(left)
}

func (run *scan) memberTarget(call *ts.Node) string {
	left := run.assignLeft(call)
	if left == nil || left.Type(run.lang) != kindAttribute {
		return ""
	}
	return run.text(left)
}

func (run *scan) isStatement(call *ts.Node) bool {
	parent := call.Parent()
	if parent == nil {
		return false
	}
	// The grammar drops the expression_statement wrapper, so a bare call sits directly in its block.
	switch parent.Type(run.lang) {
	case "expression_statement", "module", "block":
		return true
	}
	return false
}

func (run *scan) isReturned(call *ts.Node) bool {
	parent := call.Parent()
	return parent != nil && parent.Type(run.lang) == "return_statement"
}
