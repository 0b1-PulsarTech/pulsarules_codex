package typeescapes

import (
	"math"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type exitGuard struct {
	subject    string
	from, till int
	kind       syntax.CastGuard
}

func (run *scan) enter(node *ast.Node) {
	run.track(node)
	if node.Kind == ast.KindCallExpression && run.isMembershipCall(node) {
		for _, arg := range node.AsCallExpression().Arguments.Nodes {
			run.members[ast.SkipParentheses(arg)] = true
		}
	}
	if node.Kind == ast.KindIfStatement {
		run.enclosing(node.AsIfStatement())
	}
	if !ast.IsFunctionLike(node) {
		return
	}
	body := node.Body()
	if body == nil || body.Kind != ast.KindBlock {
		return
	}
	for _, stmt := range body.AsBlock().Statements.Nodes {
		if stmt.Kind != ast.KindIfStatement {
			continue
		}
		branch := stmt.AsIfStatement()
		if branch.ElseStatement != nil || !exits(branch.ThenStatement) {
			continue
		}
		for _, subject := range run.negated(branch.Expression) {
			run.guards = append(run.guards, exitGuard{
				subject: subject, from: stmt.End(), till: math.MaxInt, kind: syntax.GuardEarlyExit,
			})
		}
	}
}

func (run *scan) guardOf(node *ast.Node, operand string) syntax.CastGuard {
	if run.members[node] {
		return syntax.GuardMembership
	}
	operand = strings.TrimSpace(operand)
	for _, guard := range run.guards {
		inside := node.Pos() >= guard.from && node.End() <= guard.till
		if guard.subject == operand && inside && run.holds(guard, node) {
			return guard.kind
		}
	}
	return syntax.GuardNone
}

func (run *scan) enclosing(branch *ast.IfStatement) {
	then := branch.ThenStatement
	for _, subject := range run.positive(ast.SkipParentheses(branch.Expression)) {
		run.guards = append(run.guards, exitGuard{
			subject: subject, from: then.Pos(), till: then.End(), kind: syntax.GuardEnclosing,
		})
	}
}

func calleeName(call *ast.Node) string {
	callee := ast.SkipParentheses(call.AsCallExpression().Expression)
	if callee.Kind != ast.KindPropertyAccessExpression {
		return ""
	}
	return callee.AsPropertyAccessExpression().Name().Text()
}

func (run *scan) isMembershipCall(node *ast.Node) bool {
	switch calleeName(node) {
	case "includes", "has", "contains", "indexOf":
		return true
	}
	return false
}

func (run *scan) isBooleanLookup(node *ast.Node) bool {
	switch calleeName(node) {
	case "includes", "has", "contains":
		return true
	}
	return false
}

func (run *scan) negated(cond *ast.Node) []string {
	cond = ast.SkipParentheses(cond)
	switch cond.Kind {
	case ast.KindBinaryExpression:
		binary := cond.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindBarBarToken:
			return append(run.negated(binary.Left), run.negated(binary.Right)...)
		case ast.KindExclamationEqualsEqualsToken, ast.KindExclamationEqualsToken:
			return run.typeofSubject(binary.Left, binary.Right)
		}
		if subject, found, ok := run.indexLookup(binary); ok && !found {
			return []string{subject}
		}
	case ast.KindPrefixUnaryExpression:
		unary := cond.AsPrefixUnaryExpression()
		if unary.Operator == ast.KindExclamationToken {
			return run.positive(ast.SkipParentheses(unary.Operand))
		}
	}
	return nil
}

func (run *scan) positive(cond *ast.Node) []string {
	switch cond.Kind {
	case ast.KindCallExpression:
		args := cond.AsCallExpression().Arguments.Nodes
		if run.isBooleanLookup(cond) && len(args) == 1 {
			return []string{run.slice(args[0])}
		}
	case ast.KindBinaryExpression:
		binary := cond.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindAmpersandAmpersandToken:
			return append(
				run.positive(ast.SkipParentheses(binary.Left)),
				run.positive(ast.SkipParentheses(binary.Right))...,
			)
		case ast.KindInstanceOfKeyword:
			return []string{run.slice(binary.Left)}
		case ast.KindEqualsEqualsEqualsToken, ast.KindEqualsEqualsToken:
			return run.typeofSubject(binary.Left, binary.Right)
		}
		if subject, found, ok := run.indexLookup(binary); ok && found {
			return []string{subject}
		}
	}
	return nil
}

func (run *scan) typeofSubject(left, right *ast.Node) []string {
	left, right = ast.SkipParentheses(left), ast.SkipParentheses(right)
	for _, pair := range [][2]*ast.Node{{left, right}, {right, left}} {
		if pair[0].Kind != ast.KindTypeOfExpression {
			continue
		}
		switch strings.Trim(run.slice(pair[1]), `"'`) {
		case "object", "function":
			return nil
		}
		return []string{run.slice(pair[0].AsTypeOfExpression().Expression)}
	}
	return nil
}

func exits(stmt *ast.Node) bool {
	switch stmt.Kind {
	case ast.KindReturnStatement, ast.KindThrowStatement,
		ast.KindContinueStatement, ast.KindBreakStatement:
		return true
	case ast.KindBlock:
		list := stmt.AsBlock().Statements.Nodes
		return len(list) > 0 && exits(list[len(list)-1])
	}
	return false
}
