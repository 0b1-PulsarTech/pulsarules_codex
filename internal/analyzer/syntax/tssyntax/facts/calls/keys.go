package calls

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func objectKeys(args []*ast.Node) []string {
	var found []string
	for _, arg := range args {
		if arg.Kind != ast.KindObjectLiteralExpression {
			continue
		}
		for _, property := range arg.AsObjectLiteralExpression().Properties.Nodes {
			switch property.Kind {
			case ast.KindSpreadAssignment:
				found = append(found, "...")
			case ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment,
				ast.KindMethodDeclaration:
				found = append(found, property.Name().Text())
			}
		}
	}
	return found
}
