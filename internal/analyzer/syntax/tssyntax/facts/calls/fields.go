package calls

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/namechain"
)

func (run *scan) field(node *ast.Node) {
	if !isFieldDeclaration(node) {
		return
	}
	name, typed := node.Name(), node.Type()
	if name == nil || typed == nil || name.Kind != ast.KindIdentifier {
		return
	}
	run.facts.Fields = append(run.facts.Fields, syntax.Field{
		Name: name.Text(),
		Line: run.lineAt(name.Pos()),
		Type: strings.Join(strings.Fields(run.sourceOf(typed)), ""),
	})
}

func (run *scan) memberTarget(call *ast.Node) string {
	parent := call.Parent
	if parent == nil || parent.Kind != ast.KindBinaryExpression {
		return ""
	}
	binary := parent.AsBinaryExpression()
	if binary.OperatorToken.Kind != ast.KindEqualsToken || binary.Right != call ||
		binary.Left.Kind != ast.KindPropertyAccessExpression {
		return ""
	}
	chain, ok := namechain.Of(binary.Left)
	if !ok {
		return ""
	}
	return strings.Join(chain, ".")
}

func isFieldDeclaration(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindPropertyDeclaration, ast.KindPropertySignature:
		return true
	case ast.KindParameter:
		return ast.HasSyntacticModifier(node, ast.ModifierFlagsParameterPropertyModifier)
	}
	return false
}
