package branchreads

import "github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

func Collect(body *ast.Node) map[string]bool {
	read := map[string]bool{}
	var each ast.Visitor
	each = func(node *ast.Node) bool {
		if condition := conditionOf(node); condition != nil {
			names(condition, read)
		}
		node.ForEachChild(each)
		return false
	}
	each(body)
	return read
}

func conditionOf(node *ast.Node) *ast.Node {
	switch node.Kind {
	case ast.KindIfStatement:
		return node.AsIfStatement().Expression
	case ast.KindConditionalExpression:
		return node.AsConditionalExpression().Condition
	case ast.KindSwitchStatement:
		return node.AsSwitchStatement().Expression
	case ast.KindCaseClause:
		return node.AsCaseOrDefaultClause().Expression
	}
	return nil
}

func names(expr *ast.Node, into map[string]bool) {
	switch expr.Kind {
	case ast.KindIdentifier:
		into[expr.Text()] = true
		return
	case ast.KindPropertyAccessExpression:
		names(expr.AsPropertyAccessExpression().Expression, into)
		return
	case ast.KindCallExpression:
		names(expr.AsCallExpression().Expression, into)
		return
	}
	expr.ForEachChild(func(child *ast.Node) bool {
		names(child, into)
		return false
	})
}
