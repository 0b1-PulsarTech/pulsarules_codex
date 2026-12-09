package typeescapes

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type exitGuard struct {
	subject string
	from    int
}

var membershipCalls = []string{"includes", "has", "contains", "indexOf"}

func (run *scan) enter(node *ast.Node) {
	if node.Kind == ast.KindCallExpression && run.isMembershipCall(node) {
		for _, arg := range node.AsCallExpression().Arguments.Nodes {
			run.members[ast.SkipParentheses(arg)] = true
		}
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
			run.guards = append(run.guards, exitGuard{subject: subject, from: stmt.End()})
		}
	}
}

func (run *scan) guardOf(node *ast.Node, operand string) syntax.CastGuard {
	if run.members[node] {
		return syntax.GuardMembership
	}
	operand = strings.TrimSpace(operand)
	isProved := slices.ContainsFunc(run.guards, func(guard exitGuard) bool {
		return guard.subject == operand && node.Pos() >= guard.from
	})
	if isProved {
		return syntax.GuardEarlyExit
	}
	return syntax.GuardNone
}

func (run *scan) isMembershipCall(node *ast.Node) bool {
	callee := ast.SkipParentheses(node.AsCallExpression().Expression)
	return callee.Kind == ast.KindPropertyAccessExpression &&
		slices.Contains(membershipCalls, callee.AsPropertyAccessExpression().Name().Text())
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
		if run.isMembershipCall(cond) && len(args) == 1 {
			return []string{run.slice(args[0])}
		}
	case ast.KindBinaryExpression:
		binary := cond.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindInstanceOfKeyword:
			return []string{run.slice(binary.Left)}
		case ast.KindEqualsEqualsEqualsToken, ast.KindEqualsEqualsToken:
			return run.typeofSubject(binary.Left, binary.Right)
		}
	}
	return nil
}

func (run *scan) typeofSubject(left, right *ast.Node) []string {
	for _, side := range []*ast.Node{ast.SkipParentheses(left), ast.SkipParentheses(right)} {
		if side.Kind == ast.KindTypeOfExpression {
			return []string{run.slice(side.AsTypeOfExpression().Expression)}
		}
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
