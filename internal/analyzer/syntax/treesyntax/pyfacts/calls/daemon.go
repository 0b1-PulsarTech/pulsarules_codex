package calls

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) isDaemon(call *ts.Node) bool {
	return run.daemonKeyword(call) || run.daemonAttribute(call)
}

func (run *scan) daemonKeyword(call *ts.Node) bool {
	args := call.ChildByFieldName(fieldArgs, run.lang)
	if args == nil {
		return false
	}
	for idx := range args.NamedChildCount() {
		arg := args.NamedChild(idx)
		if arg.Type(run.lang) != "keyword_argument" {
			continue
		}
		name := run.text(arg.ChildByFieldName("name", run.lang))
		if name == "daemon" && run.text(arg.ChildByFieldName("value", run.lang)) == "True" {
			return true
		}
	}
	return false
}

func (run *scan) daemonAttribute(call *ts.Node) bool {
	left := run.assignLeft(call)
	if left == nil {
		return false
	}
	want := run.text(left) + ".daemon"
	block := call.Parent().Parent()
	for block != nil && block.Type(run.lang) == "expression_statement" {
		block = block.Parent()
	}
	if block == nil {
		return false
	}
	for idx := range block.NamedChildCount() {
		sibling := block.NamedChild(idx)
		if sibling.Type(run.lang) == "expression_statement" && sibling.NamedChildCount() > 0 {
			sibling = sibling.NamedChild(0)
		}
		if run.setsTrue(sibling, want) || run.callsSetDaemon(sibling, run.text(left)) {
			return true
		}
	}
	return false
}

func (run *scan) setsTrue(node *ts.Node, target string) bool {
	if node.Type(run.lang) != "assignment" {
		return false
	}
	return run.text(node.ChildByFieldName("left", run.lang)) == target &&
		run.text(node.ChildByFieldName("right", run.lang)) == "True"
}

func (run *scan) callsSetDaemon(node *ts.Node, handle string) bool {
	if node.Type(run.lang) != kindCall {
		return false
	}
	args := node.ChildByFieldName(fieldArgs, run.lang)
	return run.text(node.ChildByFieldName(fieldFunction, run.lang)) == handle+".setDaemon" &&
		args != nil && args.NamedChildCount() == 1 && run.text(args.NamedChild(0)) == "True"
}
