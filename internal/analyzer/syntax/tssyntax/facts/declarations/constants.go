package declarations

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
			if name == nil || name.Kind != ast.KindIdentifier || initial == nil {
				continue
			}
			item := syntax.Constant{
				Name:     name.Text(),
				Value:    text[scanner.SkipTrivia(text, initial.Pos()):initial.End()],
				Exported: public || exported[name.Text()],
			}
			switch initial.Kind {
			case ast.KindIdentifier:
				item.Alias = initial.Text()
			case ast.KindNumericLiteral:
				measure := duration.Scalar(language.TypeScript, item.Value)
				item.Millis, item.HasMillis = measure.Millis, measure.HasMillis
			default:
				continue
			}
			found = append(found, item)
		}
	}
	return found
}
