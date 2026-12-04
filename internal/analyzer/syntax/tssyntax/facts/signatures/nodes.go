package signatures

import "github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

func isSignatureKind(kind ast.Kind) bool {
	switch kind {
	case ast.KindMethodSignature, ast.KindFunctionType, ast.KindCallSignature,
		ast.KindFunctionDeclaration, ast.KindMethodDeclaration:
		return true
	}
	return false
}

func scanBodiless(root *ast.Node) []*ast.Node {
	var found []*ast.Node
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		// The parser appends cloned CommonJS export nodes to a JS file's statements.
		if node.Flags&ast.NodeFlagsReparsed != 0 {
			return false
		}
		if isSignatureKind(node.Kind) && node.Body() == nil {
			found = append(found, node)
		}
		node.ForEachChild(visit)
		return false
	}
	root.ForEachChild(visit)
	return found
}
