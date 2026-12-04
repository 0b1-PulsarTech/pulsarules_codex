package calls

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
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

func isFieldDeclaration(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindPropertyDeclaration, ast.KindPropertySignature:
		return true
	case ast.KindParameter:
		return ast.HasSyntacticModifier(node, ast.ModifierFlagsParameterPropertyModifier)
	}
	return false
}
