package signatures

import "github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

func paramDefaults(node *ast.Node) []string {
	var found []string
	for _, param := range node.Parameters() {
		initializer := param.AsParameterDeclaration().Initializer
		if initializer != nil {
			found = identifiersOf(initializer, found)
		}
	}
	return found
}

func identifiersOf(node *ast.Node, found []string) []string {
	if node.Kind == ast.KindIdentifier {
		found = append(found, node.Text())
	}
	node.ForEachChild(func(child *ast.Node) bool {
		found = identifiersOf(child, found)
		return false
	})
	return found
}
