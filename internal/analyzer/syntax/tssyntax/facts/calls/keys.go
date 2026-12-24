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
				found = append(found, keyName(property.Name()))
			}
		}
	}
	return found
}

func keyName(name *ast.Node) string {
	// A computed key is only known at run time, so rules read it as opaque, like Go's unnamed key.
	if name.Kind == ast.KindComputedPropertyName {
		return "*"
	}
	return name.Text()
}
