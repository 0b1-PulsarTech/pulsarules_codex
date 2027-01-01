package holds

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/holdstate"
)

func (run *scan) use(node *ast.Node) {
	child := node
	for child.Parent.Kind == ast.KindParenthesizedExpression ||
		child.Parent.Kind == ast.KindNonNullExpression {
		child = child.Parent
	}
	parent := child.Parent
	if onlySpells(parent, child) {
		return
	}
	name := node.Text()
	// A use from an inner scope hands the value of an outer name to that scope.
	for _, outer := range run.frames[:len(run.frames)-1] {
		holdstate.Of(outer.locals, name).Drop()
	}
	run.read(holdstate.Of(run.frames[len(run.frames)-1].locals, name), parent, child)
}

func onlySpells(parent, child *ast.Node) bool {
	switch parent.Kind {
	case ast.KindPropertyAccessExpression, ast.KindPropertyAssignment, ast.KindVariableDeclaration:
		return parent.Name() == child
	case ast.KindBinaryExpression:
		binary := parent.AsBinaryExpression()
		// A new write into the name is not a use of the value.
		return binary.OperatorToken.Kind == ast.KindEqualsToken && binary.Left == child
	}
	return false
}

func (run *scan) read(state *holdstate.State, parent, child *ast.Node) {
	switch parent.Kind {
	case ast.KindPropertyAccessExpression:
		if above := parent.Parent; above.Kind == ast.KindCallExpression &&
			above.Expression() == parent {
			state.Use(parent.Name().Text())
			return
		}
		state.Take(parent.Name().Text())
	case ast.KindCallExpression:
		if !slices.Contains(parent.Arguments(), child) {
			state.Drop()
		}
		state.Give(run.callee(parent).CalleePath())
	case ast.KindBinaryExpression:
		if !isComparison(parent.AsBinaryExpression().OperatorToken.Kind) {
			state.Drop()
		}
	default:
		state.Drop()
	}
}

func isComparison(kind ast.Kind) bool {
	switch kind {
	case ast.KindEqualsEqualsToken, ast.KindExclamationEqualsToken,
		ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken:
		return true
	}
	return false
}
