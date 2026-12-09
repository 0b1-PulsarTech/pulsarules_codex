package names

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (scan *collector) typeSpec(spec *ast.TypeSpec) {
	name := scan.addRole(spec.Name, syntax.NameType, roleJudged)
	if name == nil {
		return
	}
	name.Alias = spec.Assign.IsValid()
	name.Local = !scan.topTypes[spec]
	if iface, isInterface := spec.Type.(*ast.InterfaceType); isInterface {
		name.Interface = true
		name.Constraint, name.Embeds = constraintFacts(iface)
	}
}

func topLevelTypes(file *ast.File) map[*ast.TypeSpec]bool {
	top := map[*ast.TypeSpec]bool{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if typed, isType := spec.(*ast.TypeSpec); isType {
				top[typed] = true
			}
		}
	}
	return top
}
