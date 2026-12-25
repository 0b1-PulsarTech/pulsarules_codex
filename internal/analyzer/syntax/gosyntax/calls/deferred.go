package calls

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/panics"
)

type loopScope struct {
	body  *ast.BlockStmt
	label string
}

type exitKind int

const (
	exitNone exitKind = iota
	exitFunction
	exitBreak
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
			deferStmt.Call != nil && deferredInLoop(stack) {
			found[deferStmt.Call] = true
		}
		stack = append(stack, node)
		return true
	})
	return found
}

func deferredInLoop(stack []ast.Node) bool {
	loops := enclosingLoops(stack)
	killed := make([]bool, len(loops))
	for index, loop := range loops {
		if hasContinueTargeting(loop.body, loop.label) {
			return true
		}
		if killed[index] {
			continue
		}
		exit, branch := lastExit(loop.body)
		switch exit {
		case exitNone:
			return true
		case exitFunction:
			killRange(killed, index, len(loops)-1)
		case exitBreak:
			killBreak(killed, loops, index, branch)
		}
	}
	return false
}

func enclosingLoops(stack []ast.Node) []loopScope {
	var loops []loopScope
	for index, node := range slices.Backward(stack) {
		switch typed := node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return loops
		case *ast.ForStmt:
			loops = append(loops, loopScope{body: typed.Body, label: labelOf(stack, index, typed)})
		case *ast.RangeStmt:
			loops = append(loops, loopScope{body: typed.Body, label: labelOf(stack, index, typed)})
		}
	}
	return loops
}

func labelOf(stack []ast.Node, index int, stmt ast.Stmt) string {
	if index == 0 {
		return ""
	}
	labeled, ok := stack[index-1].(*ast.LabeledStmt)
	if !ok || labeled.Stmt != stmt {
		return ""
	}
	return labeled.Label.Name
}

func lastExit(body *ast.BlockStmt) (exitKind, *ast.BranchStmt) {
	if body == nil || len(body.List) == 0 {
		return exitNone, nil
	}
	last := body.List[len(body.List)-1]
	if labeled, ok := last.(*ast.LabeledStmt); ok {
		last = labeled.Stmt
	}
	switch stmt := last.(type) {
	case *ast.ReturnStmt:
		return exitFunction, nil
	case *ast.ExprStmt:
		if panics.IsCall(stmt.X) {
			return exitFunction, nil
		}
	case *ast.BranchStmt:
		if stmt.Tok == token.BREAK {
			return exitBreak, stmt
		}
	}
	return exitNone, nil
}

func killRange(killed []bool, start, end int) {
	for index := start; index <= end; index++ {
		killed[index] = true
	}
}

func killBreak(killed []bool, loops []loopScope, index int, branch *ast.BranchStmt) {
	for target := index; target < len(loops); target++ {
		if branch.Label != nil && loops[target].label == branch.Label.Name {
			killRange(killed, index, target)
			return
		}
	}
	killRange(killed, index, index)
}

func hasContinueTargeting(body *ast.BlockStmt, label string) bool {
	if body == nil {
		return false
	}
	found := false
	nestedLoops := 0
	var stack []ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if found {
			return false
		}
		if node == nil {
			if isLoopNode(stack[len(stack)-1]) {
				nestedLoops--
			}
			stack = stack[:len(stack)-1]
			return true
		}
		if _, isLiteral := node.(*ast.FuncLit); isLiteral {
			return false
		}
		branch, isBranch := node.(*ast.BranchStmt)
		if isBranch && branch.Tok == token.CONTINUE &&
			continueTargets(branch, label, nestedLoops > 0) {
			found = true
			return false
		}
		if isLoopNode(node) {
			nestedLoops++
		}
		stack = append(stack, node)
		return true
	})
	return found
}

func continueTargets(branch *ast.BranchStmt, label string, nestedLoop bool) bool {
	if branch.Label == nil {
		return !nestedLoop
	}
	return label != "" && branch.Label.Name == label
}

func isLoopNode(node ast.Node) bool {
	switch node.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return true
	default:
		return false
	}
}
