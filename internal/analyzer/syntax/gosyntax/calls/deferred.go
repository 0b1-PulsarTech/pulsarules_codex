package calls

import (
	"go/ast"
	"slices"
)

func deferredCalls(file *ast.File) map[*ast.CallExpr]bool {
	found := map[*ast.CallExpr]bool{}
	var stack []ast.Node
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if deferStmt, isDefer := node.(*ast.DeferStmt); isDefer &&
			deferStmt.Call != nil && deferredInLoop(stack, deferStmt) {
			found[deferStmt.Call] = true
		}
		stack = append(stack, node)
		return true
	})
	return found
}

func deferredInLoop(stack []ast.Node, deferStmt *ast.DeferStmt) bool {
	current := flow{falls: true}
	var node ast.Node = deferStmt
	for index, parent := range slices.Backward(stack) {
		switch typed := parent.(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			current = climbList(current, node, parent)
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			current = current.breakAsFallthrough(labelOf(stack, index, parent))
		case *ast.ForStmt, *ast.RangeStmt:
			next, repeats := current.climbLoop(labelOf(stack, index, parent))
			if repeats {
				return true
			}
			current = next
		case *ast.LabeledStmt:
			current = current.removeBreaks(func(breakLabel string) bool {
				return breakLabel == typed.Label.Name
			})
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		}
		if current.isEmpty() {
			return false
		}
		node = parent
	}
	return false
}

func climbList(current flow, node, parent ast.Node) flow {
	switch typed := parent.(type) {
	case *ast.BlockStmt:
		switch node.(type) {
		case *ast.CaseClause, *ast.CommClause:
			return current
		}
		return current.then(flowAfter(typed.List, node))
	case *ast.CaseClause:
		return current.then(flowAfter(typed.Body, node))
	case *ast.CommClause:
		return current.then(flowAfter(typed.Body, node))
	}
	return current
}

func flowAfter(list []ast.Stmt, node ast.Node) flow {
	for index, stmt := range list {
		if ast.Node(stmt) == node {
			return flowOfList(list[index+1:])
		}
	}
	return flow{falls: true}
}

func labelOf(stack []ast.Node, index int, node ast.Node) string {
	if index == 0 {
		return ""
	}
	labeled, ok := stack[index-1].(*ast.LabeledStmt)
	if !ok || ast.Node(labeled.Stmt) != node {
		return ""
	}
	return labeled.Label.Name
}

func (current flow) then(other flow) flow {
	if !current.falls {
		return current
	}
	return flow{
		falls:     other.falls,
		breaks:    slices.Concat(current.breaks, other.breaks),
		continues: slices.Concat(current.continues, other.continues),
	}
}

func (current flow) climbLoop(ownLabel string) (flow, bool) {
	if current.falls || hasContinue(current.continues, ownLabel) {
		return current, true
	}
	var keptBreaks []string
	broken := false
	for _, label := range current.breaks {
		if targeted(label, ownLabel) {
			broken = true
			continue
		}
		keptBreaks = append(keptBreaks, label)
	}
	if broken {
		current.falls = true
		current.breaks = keptBreaks
	}
	return current, false
}

func hasContinue(labels []string, ownLabel string) bool {
	for _, label := range labels {
		if targeted(label, ownLabel) {
			return true
		}
	}
	return false
}

func targeted(label, ownLabel string) bool {
	return label == "" || (ownLabel != "" && label == ownLabel)
}

func (current flow) breakAsFallthrough(ownLabel string) flow {
	return current.removeBreaks(func(label string) bool {
		return targeted(label, ownLabel)
	})
}

func (current flow) removeBreaks(match func(string) bool) flow {
	breaks := slices.Clone(current.breaks)
	current.breaks = slices.DeleteFunc(breaks, match)
	if len(current.breaks) == len(breaks) {
		return current
	}
	current.falls = true
	return current
}

func (current flow) isEmpty() bool {
	return !current.falls && len(current.breaks) == 0 && len(current.continues) == 0
}
