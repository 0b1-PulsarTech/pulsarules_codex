package signatures

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

type reader struct {
	text  string
	lines tsparse.Lines
}

func (read reader) textOf(node *ast.Node) string {
	return read.text[scanner.SkipTrivia(read.text, node.Pos()):node.End()]
}

func (read reader) lineOf(node *ast.Node) int {
	return read.lines.Of(scanner.SkipTrivia(read.text, node.Pos()))
}

func (read reader) nameOf(node *ast.Node) string {
	if name := node.Name(); name != nil {
		return read.textOf(name)
	}
	parent := node.Parent
	if parent != nil && parent.Kind == ast.KindTypeAliasDeclaration {
		return read.textOf(parent.Name())
	}
	return "function type"
}

func (read reader) results(node *ast.Node) []syntax.Result {
	like := node.FunctionLikeData()
	if like == nil || like.Type == nil {
		return nil
	}
	returned := unwrap(like.Type)
	if returned.Kind != ast.KindTupleType {
		return nil
	}
	var found []syntax.Result
	for _, element := range returned.Elements() {
		found = append(found, read.element(element))
	}
	return found
}

func (read reader) returns(node *ast.Node) string {
	like := node.FunctionLikeData()
	if like == nil || like.Type == nil {
		return ""
	}
	return read.textOf(like.Type)
}

func isPrivate(node *ast.Node) bool {
	name := node.Name()
	return node.ModifierFlags()&ast.ModifierFlagsNonPublicAccessibilityModifier != 0 ||
		name != nil && name.Kind == ast.KindPrivateIdentifier
}

func (read reader) element(element *ast.Node) syntax.Result {
	if element.Kind != ast.KindNamedTupleMember {
		return syntax.Result{Type: read.textOf(element)}
	}
	member := element.AsNamedTupleMember()
	return syntax.Result{Name: member.Name().Text(), Type: read.textOf(member.Type)}
}

func unwrap(node *ast.Node) *ast.Node {
	// A tuple behind parentheses, readonly or one Promise layer is still the returned tuple.
	for {
		switch {
		case node.Kind == ast.KindParenthesizedType || isReadonly(node):
			node = node.Type()
		case isPromiseOfOne(node):
			node = node.TypeArguments()[0]
		default:
			return node
		}
	}
}

func isReadonly(node *ast.Node) bool {
	return node.Kind == ast.KindTypeOperator &&
		node.AsTypeOperatorNode().Operator == ast.KindReadonlyKeyword
}

func isPromiseOfOne(node *ast.Node) bool {
	if node.Kind != ast.KindTypeReference || len(node.TypeArguments()) != 1 {
		return false
	}
	name := node.AsTypeReferenceNode().TypeName
	return name.Kind == ast.KindIdentifier && name.Text() == "Promise"
}
