package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *collector) addElses(node *ts.Node) {
	allExit := true
	for _, block := range run.blocksOf(node) {
		allExit = allExit && run.bodyExits(block)
	}
	for idx := range node.NamedChildCount() {
		clause := node.NamedChild(idx)
		kind := run.kindOf(clause)
		if kind != kindElif && kind != kindElse {
			continue
		}
		branch := syntax.Else{Line: run.line(clause), AfterExit: allExit}
		if kind == kindElse {
			branch.Exit = run.firstExit(clause)
		}
		run.out.Elses = append(run.out.Elses, branch)
		for _, block := range run.blocksOf(clause) {
			allExit = allExit && run.bodyExits(block)
		}
	}
}

func (run *collector) bodyExits(block *ts.Node) bool {
	count := block.NamedChildCount()
	if count == 0 {
		return false
	}
	switch run.kindOf(block.NamedChild(count - 1)) {
	case kindReturn, kindRaise, kindContinue, kindBreak:
		return true
	}
	return false
}

func (run *collector) firstExit(clause *ts.Node) syntax.Exit {
	for _, block := range run.blocksOf(clause) {
		for _, stmt := range run.statementsOf(block) {
			if exit, ok := run.exitOf(stmt); ok {
				return exit
			}
		}
	}
	return syntax.Exit{}
}

func (run *collector) exitOf(stmt *ts.Node) (syntax.Exit, bool) {
	switch run.kindOf(stmt) {
	case kindReturn:
		return syntax.Exit{Kind: syntax.ExitReturn, Token: "return"}, true
	case kindRaise:
		return syntax.Exit{Kind: syntax.ExitPanic, Token: "raise"}, true
	case kindFor:
		return syntax.Exit{Kind: syntax.ExitLoop, Token: "for"}, true
	case kindWhile:
		return syntax.Exit{Kind: syntax.ExitLoop, Token: "while"}, true
	case kindContinue:
		return syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"}, true
	case kindBreak:
		return syntax.Exit{Kind: syntax.ExitBranch, Token: "break"}, true
	}
	return syntax.Exit{}, false
}
