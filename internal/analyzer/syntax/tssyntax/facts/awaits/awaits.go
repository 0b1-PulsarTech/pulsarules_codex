package awaits

import "github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

func Awaitable(node *ast.Node) bool {
	body := node.BodyData()
	if body != nil && body.AsteriskToken != nil {
		return false
	}
	if ast.HasSyntacticModifier(node, ast.ModifierFlagsAsync) {
		return true
	}
	declared := node.Type()
	if declared == nil || declared.Kind != ast.KindTypeReference {
		return false
	}
	name := declared.AsTypeReferenceNode().TypeName
	return name.Kind == ast.KindIdentifier && name.Text() == "Promise"
}

func MemberClass(node *ast.Node) string {
	member := node
	if parent := node.Parent; parent != nil && parent.Kind == ast.KindPropertyDeclaration {
		member = parent
	}
	owner := member.Parent
	// A static member is not what this reaches from an instance method, nor the reverse.
	if ast.HasSyntacticModifier(member, ast.ModifierFlagsStatic) ||
		owner == nil || !ast.IsClassLike(owner) || owner.Name() == nil {
		return ""
	}
	return owner.Name().Text()
}

func IsTopLevel(node *ast.Node) bool {
	outer := node
	if parent := node.Parent; parent != nil && parent.Kind == ast.KindVariableDeclaration {
		outer = parent.Parent.Parent
	}
	return outer.Parent != nil && outer.Parent.Kind == ast.KindSourceFile
}
