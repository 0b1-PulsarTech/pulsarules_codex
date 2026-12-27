package namechain

import "github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

func Of(node *ast.Node) ([]string, bool) {
	switch node.Kind {
	case ast.KindIdentifier:
		return []string{node.Text()}, true
	case ast.KindThisKeyword:
		return []string{"this"}, true
	case ast.KindPropertyAccessExpression:
		base, ok := Of(node.Expression())
		if !ok {
			return nil, false
		}
		return append(base, node.Name().Text()), true
	}
	return nil, false
}
