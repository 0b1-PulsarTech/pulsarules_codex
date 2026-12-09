package valuedecls

import (
	"go/ast"
	"go/token"
)

type ownerKey struct {
	file   string
	offset int
	label  string
}

type use struct {
	file  string
	line  int
	owner ownerKey
}

type dirUses struct {
	complete bool
	byName   map[string][]use
}

func scanDir(units []unit, complete bool) *dirUses {
	tracked := make(map[string]bool)
	for _, one := range units {
		for _, name := range valueNames(one.tree) {
			tracked[name] = true
		}
	}
	uses := &dirUses{complete: complete, byName: map[string][]use{}}
	for _, one := range units {
		walker := &useWalker{unit: one, tracked: tracked, uses: uses}
		ast.Walk(walker, one.tree)
	}
	return uses
}

func valueNames(tree *ast.File) []string {
	var names []string
	for _, decl := range tree.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || (gen.Tok != token.CONST && gen.Tok != token.VAR) {
			continue
		}
		for _, spec := range gen.Specs {
			if vs, isValue := spec.(*ast.ValueSpec); isValue {
				for _, name := range vs.Names {
					names = append(names, name.Name)
				}
			}
		}
	}
	return names
}

type useWalker struct {
	unit    unit
	tracked map[string]bool
	uses    *dirUses
	owner   ownerKey
}

func (walker *useWalker) Visit(node ast.Node) ast.Visitor {
	switch typed := node.(type) {
	case nil:
		return nil
	case *ast.Ident:
		if walker.tracked[typed.Name] {
			pos := walker.unit.fset.Position(typed.Pos())
			walker.uses.byName[typed.Name] = append(walker.uses.byName[typed.Name],
				use{file: walker.unit.path, line: pos.Line, owner: walker.owner})
		}
		return nil
	case *ast.FuncDecl:
		return walker.within(typed.Pos(), typed.Name.Name)
	case *ast.FuncLit:
		return walker.within(typed.Pos(), "the enclosing closure")
	}
	return walker
}

func (walker *useWalker) within(pos token.Pos, label string) *useWalker {
	inner := *walker
	inner.owner = ownerKey{
		file: walker.unit.path, offset: walker.unit.fset.Position(pos).Offset, label: label,
	}
	return &inner
}
