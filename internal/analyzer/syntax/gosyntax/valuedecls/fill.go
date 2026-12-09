package valuedecls

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func (index *Index) Fill(summary *syntax.File, file string, tree *ast.File) {
	dir := path.Dir(file)
	if tree == nil || !gomod.IsPackageDir(dir) {
		return
	}
	summary.Caps |= syntax.CapDeclarations
	uses := index.usesOf(dir)
	byLine := make(map[declKey]int, len(summary.Declarations))
	for pos, decl := range summary.Declarations {
		byLine[declKey{decl.Name, decl.Line}] = pos
	}
	for _, decl := range tree.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || (gen.Tok != token.CONST && gen.Tok != token.VAR) {
			continue
		}
		for _, spec := range gen.Specs {
			if vs, isValue := spec.(*ast.ValueSpec); isValue {
				summary.Declarations = index.fillSpec(summary.Declarations, byLine, specScan{
					gen: gen, spec: vs, file: file, uses: uses, tree: tree,
				})
			}
		}
	}
	slices.SortStableFunc(summary.Declarations, func(left, right syntax.Declaration) int {
		return left.Line - right.Line
	})
}

type declKey struct {
	name string
	line int
}

type specScan struct {
	gen  *ast.GenDecl
	spec *ast.ValueSpec
	file string
	uses *dirUses
	tree *ast.File
}

func (index *Index) fillSpec(
	decls []syntax.Declaration, byLine map[declKey]int, scan specScan,
) []syntax.Declaration {
	typeName := ""
	if scan.spec.Type != nil {
		typeName = types.ExprString(scan.spec.Type)
	}
	for nameIndex, name := range scan.spec.Names {
		if name.Name == "_" {
			continue
		}
		line := index.fset.Position(name.Pos()).Line
		fact := syntax.Declaration{
			Name: name.Name, Kind: "const", Type: typeName, Line: line,
			Private: !ast.IsExported(name.Name),
			Init:    initKind(scan.spec, nameIndex),
		}
		if scan.gen.Tok == token.VAR {
			fact.Kind = "var"
			fact.Ctor = sentinelCtor(scan, nameIndex)
		}
		if fact.Private {
			fact.Owners = scan.uses.ownersOf(name.Name, scan.file, line)
		}
		pos, known := byLine[declKey{name.Name, line}]
		if !known {
			decls = append(decls, fact)
			continue
		}
		decls[pos].Type, decls[pos].Init, decls[pos].Owners = fact.Type, fact.Init, fact.Owners
		decls[pos].Ctor = fact.Ctor
	}
	return decls
}

func (uses *dirUses) ownersOf(name, file string, line int) []string {
	if !uses.complete {
		return []string{""}
	}
	distinct := make(map[ownerKey]bool)
	var labels []string
	for _, found := range uses.byName[name] {
		if found.file == file && found.line == line {
			continue
		}
		if found.owner == (ownerKey{}) {
			return []string{""}
		}
		if !distinct[found.owner] {
			distinct[found.owner] = true
			labels = append(labels, found.owner.label)
		}
	}
	return labels
}
