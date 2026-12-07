package signatures

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (read reader) paramTypes(node *ast.Node) []syntax.ParamType {
	var found []syntax.ParamType
	for _, param := range node.Parameters() {
		name := param.Name()
		if name != nil && name.Kind == ast.KindIdentifier && name.Text() == "this" {
			continue
		}
		entry := syntax.ParamType{}
		if name != nil && name.Kind == ast.KindIdentifier {
			entry.Name = name.Text()
		}
		declared := param.AsParameterDeclaration()
		if declared.Type != nil {
			entry.Type = read.textOf(declared.Type)
		}
		entry.Optional = declared.QuestionToken != nil || declared.Initializer != nil
		found = append(found, entry)
	}
	return found
}
