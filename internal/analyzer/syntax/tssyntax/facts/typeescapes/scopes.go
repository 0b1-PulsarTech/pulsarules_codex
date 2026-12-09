package typeescapes

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

type scopeFrame struct {
	from  int
	names []string
}

type assignment struct {
	target string
	end    int
}

func (run *scan) track(node *ast.Node) {
	switch {
	case ast.IsFunctionLike(node):
		run.frames = append(run.frames, scopeFrame{from: node.Pos(), names: parameterNames(node)})
	case node.Kind == ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		if ast.IsAssignmentOperator(binary.OperatorToken.Kind) {
			run.assigns = append(run.assigns, assignment{run.slice(binary.Left), node.End()})
		}
	case node.Kind == ast.KindPrefixUnaryExpression:
		unary := node.AsPrefixUnaryExpression()
		if unary.Operator == ast.KindPlusPlusToken || unary.Operator == ast.KindMinusMinusToken {
			run.assigns = append(run.assigns, assignment{run.slice(unary.Operand), node.End()})
		}
	case node.Kind == ast.KindPostfixUnaryExpression:
		run.assigns = append(run.assigns, assignment{
			run.slice(node.AsPostfixUnaryExpression().Operand), node.End(),
		})
	}
}

func (run *scan) holds(guard exitGuard, node *ast.Node) bool {
	root, _, _ := strings.Cut(guard.subject, ".")
	root, _, _ = strings.Cut(root, "[")
	for _, frame := range run.frames {
		if frame.from >= guard.from {
			if slices.Contains(frame.names, root) {
				return false
			}
		}
	}
	for _, set := range run.assigns {
		if set.end > guard.from && set.end <= node.Pos() && covers(set.target, guard.subject) {
			return false
		}
	}
	return true
}

func covers(target, subject string) bool {
	return subject == target ||
		strings.HasPrefix(subject, target+".") || strings.HasPrefix(subject, target+"[")
}

func parameterNames(fn *ast.Node) []string {
	var names []string
	var collect ast.Visitor
	collect = func(child *ast.Node) bool {
		if child.Kind == ast.KindIdentifier {
			names = append(names, child.Text())
		}
		return child.ForEachChild(collect)
	}
	for _, param := range fn.Parameters() {
		if name := param.Name(); name != nil {
			collect(name)
		}
	}
	return names
}
