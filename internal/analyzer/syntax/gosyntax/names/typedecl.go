package names

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (scan *collector) typeSpec(spec *ast.TypeSpec) {
	name := scan.addRole(spec.Name, syntax.NameType, roleJudged)
	if name == nil {
		return
	}
	name.Alias = spec.Assign.IsValid()
	decl, top := scan.topTypes[spec]
	name.Local = !top
	name.Target = targetOf(spec.Type)
	if top && decl.Lparen.IsValid() {
		name.BlockLine = scan.fset.Position(decl.Pos()).Line
	}
	if iface, isInterface := spec.Type.(*ast.InterfaceType); isInterface {
		name.Interface = true
		name.Implicit = top && isConverter(decl, spec)
		name.Constraint, name.Embeds = constraintFacts(iface)
	}
}

func targetOf(expr ast.Expr) string {
	switch expr.(type) {
	case *ast.StructType, *ast.InterfaceType:
		return ""
	}
	return types.ExprString(expr)
}

func topLevelTypes(file *ast.File) map[*ast.TypeSpec]*ast.GenDecl {
	top := map[*ast.TypeSpec]*ast.GenDecl{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if typed, isType := spec.(*ast.TypeSpec); isType {
				top[typed] = gen
			}
		}
	}
	return top
}
