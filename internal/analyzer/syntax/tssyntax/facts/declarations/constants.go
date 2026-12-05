package declarations

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const ConstantCaps = syntax.CapConstants

func Constants(root *ast.SourceFile, text string, exported map[string]bool) []syntax.Constant {
	var found []syntax.Constant
	for _, stmt := range root.AsNode().Statements() {
		if stmt.Kind != ast.KindVariableStatement || isAmbient(stmt) {
			continue
		}
		list := stmt.AsVariableStatement().DeclarationList
		if bindingKind(list) != "const" {
			continue
		}
		public := ast.HasSyntacticModifier(stmt, ast.ModifierFlagsExport)
		for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
			name, initial := decl.Name(), unwrap(decl.Initializer())
			if name == nil || name.Kind != ast.KindIdentifier || initial == nil ||
				initial.Kind != ast.KindNumericLiteral {
				continue
			}
			found = append(found, syntax.Constant{
				Name:     name.Text(),
				Value:    text[scanner.SkipTrivia(text, initial.Pos()):initial.End()],
				Exported: public || exported[name.Text()],
			})
		}
	}
	return found
}
