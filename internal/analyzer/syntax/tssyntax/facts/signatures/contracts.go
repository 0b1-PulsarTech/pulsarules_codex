package signatures

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func Contracts(root *ast.SourceFile, text string) []syntax.Signature {
	read := reader{text: text, lines: tsparse.NewLines(text)}
	var found []syntax.Signature
	for _, node := range scanBodiless(root.AsNode()) {
		owner := contractOwner(node)
		if owner == "" || isPrivate(node) ||
			ast.HasSyntacticModifier(node, ast.ModifierFlagsOverride) {
			continue
		}
		found = append(found, syntax.Signature{
			Name:       read.nameOf(node),
			Owner:      owner,
			Line:       read.lineOf(node),
			EndLine:    read.lines.Of(node.End()),
			ParamTypes: read.paramTypes(node),
			Returns:    read.returns(node),
		})
	}
	return found
}

func contractOwner(node *ast.Node) string {
	parent := node.Parent
	switch {
	case parent == nil:
		return ""
	case node.Kind == ast.KindMethodDeclaration:
		if !ast.HasSyntacticModifier(node, ast.ModifierFlagsAbstract) {
			return ""
		}
	case node.Kind != ast.KindMethodSignature:
		return ""
	case parent.Kind == ast.KindTypeLiteral:
		parent = parent.Parent
	}
	switch parent.Kind {
	case ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration, ast.KindClassDeclaration:
		if parent.Name() != nil {
			return parent.Name().Text()
		}
	}
	return ""
}
