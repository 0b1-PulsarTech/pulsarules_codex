package calls

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/panics"
)

type flow struct {
	falls     bool
	breaks    []string
	continues []string
}

func flowOfList(list []ast.Stmt) flow {
	result := flow{falls: true}
	for _, stmt := range list {
		next := flowOfStatement(stmt)
		result.breaks = slices.Concat(result.breaks, next.breaks)
		result.continues = slices.Concat(result.continues, next.continues)
		result.falls = next.falls
		if !next.falls {
			break
		}
	}
	return result
}

func flowOfStatement(stmt ast.Stmt) flow {
	switch typed := stmt.(type) {
	case *ast.ReturnStmt:
		return flow{}
	case *ast.ExprStmt:
		if panics.IsCall(typed.X) {
			return flow{}
		}
		return flow{falls: true}
	case *ast.BranchStmt:
		return branchFlow(typed)
	case *ast.BlockStmt:
		return flowOfList(typed.List)
	case *ast.LabeledStmt:
		return flowOfLabeled(typed)
	case *ast.IfStmt:
		result := flowOfStatement(typed.Body)
		if typed.Else == nil {
			return result.merge(flow{falls: true})
		}
		return result.merge(flowOfStatement(typed.Else))
	case *ast.SwitchStmt:
		return flowOfSwitch(typed.Body, "")
	case *ast.TypeSwitchStmt:
		return flowOfSwitch(typed.Body, "")
	case *ast.SelectStmt:
		return flowOfSelect(typed.Body, "")
	case *ast.ForStmt:
		return flowOfFor(typed, "")
	case *ast.RangeStmt:
		return flowOfRange(typed, "")
	}
	return flow{falls: true}
}

func branchFlow(stmt *ast.BranchStmt) flow {
	label := ""
	if stmt.Label != nil {
		label = stmt.Label.Name
	}
	switch stmt.Tok {
	case token.BREAK:
		return flow{breaks: []string{label}}
	case token.CONTINUE:
		return flow{continues: []string{label}}
	case token.FALLTHROUGH:
		return flow{falls: true}
	}
	return flow{}
}

func flowOfLabeled(stmt *ast.LabeledStmt) flow {
	name := stmt.Label.Name
	switch inner := stmt.Stmt.(type) {
	case *ast.ForStmt:
		return flowOfFor(inner, name)
	case *ast.RangeStmt:
		return flowOfRange(inner, name)
	case *ast.SwitchStmt:
		return flowOfSwitch(inner.Body, name)
	case *ast.TypeSwitchStmt:
		return flowOfSwitch(inner.Body, name)
	case *ast.SelectStmt:
		return flowOfSelect(inner.Body, name)
	}
	return flowOfStatement(stmt.Stmt).removeBreaks(func(label string) bool {
		return label == name
	})
}

func flowOfSwitch(body *ast.BlockStmt, ownLabel string) flow {
	result, hasDefault := clausesFlow(body)
	if !hasDefault {
		result.falls = true
	}
	return result.breakAsFallthrough(ownLabel)
}

func flowOfSelect(body *ast.BlockStmt, ownLabel string) flow {
	result, _ := clausesFlow(body)
	return result.breakAsFallthrough(ownLabel)
}

func clausesFlow(body *ast.BlockStmt) (flow, bool) {
	result := flow{}
	hasDefault := false
	for _, stmt := range body.List {
		switch typed := stmt.(type) {
		case *ast.CaseClause:
			result = result.merge(flowOfList(typed.Body))
			hasDefault = hasDefault || typed.List == nil
		case *ast.CommClause:
			result = result.merge(flowOfList(typed.Body))
			hasDefault = hasDefault || typed.Comm == nil
		}
	}
	return result, hasDefault
}

func flowOfFor(stmt *ast.ForStmt, ownLabel string) flow {
	escaped, hasBreak := loopBodyFlow(stmt.Body, ownLabel)
	escaped.falls = stmt.Cond != nil || hasBreak
	return escaped
}

func flowOfRange(stmt *ast.RangeStmt, ownLabel string) flow {
	escaped, _ := loopBodyFlow(stmt.Body, ownLabel)
	escaped.falls = true
	return escaped
}

func loopBodyFlow(body *ast.BlockStmt, ownLabel string) (flow, bool) {
	bodyFlow := flowOfList(body.List)
	escaped := flow{}
	hasBreak := false
	for _, label := range bodyFlow.breaks {
		if targeted(label, ownLabel) {
			hasBreak = true
			continue
		}
		escaped.breaks = append(escaped.breaks, label)
	}
	for _, label := range bodyFlow.continues {
		if !targeted(label, ownLabel) {
			escaped.continues = append(escaped.continues, label)
		}
	}
	return escaped, hasBreak
}

func (current flow) merge(other flow) flow {
	return flow{
		falls:     current.falls || other.falls,
		breaks:    slices.Concat(current.breaks, other.breaks),
		continues: slices.Concat(current.continues, other.continues),
	}
}
