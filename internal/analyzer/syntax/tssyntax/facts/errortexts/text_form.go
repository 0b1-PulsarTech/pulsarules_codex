package errortexts

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

type visitKey struct {
	scope *scope
	name  string
}

func (run *scan) sourceOfSeen(
	node *ast.Node, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	node = unwrap(node)
	if node == nil {
		return "", false
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return run.aliasSource(node.Text(), stack, visiting)
	case ast.KindPropertyAccessExpression:
		if node.Name().Text() != "message" {
			return "", false
		}
		return chainSource(node.Expression())
	case ast.KindCallExpression:
		return run.callSource(node, stack, visiting)
	}
	return "", false
}

func (run *scan) callSource(
	node *ast.Node, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	callee := node.Expression()
	args := node.Arguments()
	switch callee.Kind {
	case ast.KindIdentifier:
		if callee.Text() != "String" || len(args) != 1 {
			return "", false
		}
		return chainSource(args[0])
	case ast.KindPropertyAccessExpression:
		name := callee.Name().Text()
		if name == "toString" && len(args) == 0 {
			return chainSource(callee.Expression())
		}
		if len(args) == 0 && isCaseTrim(name) {
			return run.sourceOfSeen(callee.Expression(), stack, visiting)
		}
	}
	return "", false
}

func isCaseTrim(name string) bool {
	switch name {
	case "toLowerCase", "toUpperCase", "trim":
		return true
	}
	return false
}

func chainSource(node *ast.Node) (string, bool) {
	parts, ok := chainParts(node)
	if !ok {
		return "", false
	}
	return strings.Join(parts, "."), true
}

func chainParts(node *ast.Node) ([]string, bool) {
	node = unwrap(node)
	if node == nil {
		return nil, false
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return []string{node.Text()}, true
	case ast.KindPropertyAccessExpression:
		base, ok := chainParts(node.Expression())
		if !ok {
			return nil, false
		}
		return append(base, node.Name().Text()), true
	}
	return nil, false
}

func unwrap(node *ast.Node) *ast.Node {
	for node != nil {
		switch node.Kind {
		case ast.KindParenthesizedExpression:
			node = node.Expression()
		case ast.KindNonNullExpression:
			node = node.Expression()
		default:
			return node
		}
	}
	return nil
}

func (run *scan) aliasSource(
	name string, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	for idx, held := range slices.Backward(stack) {
		item := held.assignments[name]
		if item == nil {
			continue
		}
		if item.count != 1 || item.rhs == nil {
			return "", false
		}
		key := visitKey{scope: held, name: name}
		if visiting[key] {
			return "", false
		}
		visiting[key] = true
		source, ok := run.sourceOfSeen(item.rhs, stack[:idx+1], visiting)
		delete(visiting, key)
		return source, ok
	}
	return "", false
}
