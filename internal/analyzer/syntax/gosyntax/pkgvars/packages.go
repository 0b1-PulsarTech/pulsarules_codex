package pkgvars

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type packageKey struct{ dir, name string }

type Packages map[packageKey]Package

func BuildPackages(corpus syntax.Corpus, parsed func(string) *ast.File) Packages {
	files := make(map[packageKey][]File)
	seen := make(map[string]bool, len(corpus.Sources))
	dirs := make(map[string]bool)
	for _, source := range corpus.Sources {
		file := parsed(source.Path)
		if file == nil {
			continue
		}
		seen[source.Path] = true
		if hasVar(file) {
			dirs[path.Dir(source.Path)] = true
		}
		files = addFile(files, source.Path, file)
	}
	for dir := range dirs {
		for _, sibling := range neighbours(corpus, dir, seen) {
			files = addFile(files, sibling.Path, sibling.AST)
		}
	}
	packages := make(Packages, len(files))
	for key, group := range files {
		packages[key] = NewPackage(group)
	}
	return packages
}

func (packages Packages) Fill(
	summary *syntax.File, fset *token.FileSet, file string, tree *ast.File,
) {
	dir := path.Dir(file)
	if tree == nil || !gomod.IsPackageDir(dir) {
		return
	}
	summary.Caps |= syntax.CapDeclarations
	summary.Declarations = Collect(
		fset, file, tree, packages[packageKey{dir: dir, name: tree.Name.Name}],
	)
}

func addFile(files map[packageKey][]File, file string, tree *ast.File) map[packageKey][]File {
	if gomod.IsBuildIgnored(tree) || gomod.IsHiddenName(path.Base(file)) {
		return files
	}
	key := packageKey{dir: path.Dir(file), name: tree.Name.Name}
	files[key] = append(files[key], File{Path: file, AST: tree})
	return files
}

func hasVar(file *ast.File) bool {
	return slices.ContainsFunc(file.Decls, func(decl ast.Decl) bool {
		gen, ok := decl.(*ast.GenDecl)
		return ok && gen.Tok == token.VAR
	})
}

func neighbours(corpus syntax.Corpus, dir string, seen map[string]bool) []File {
	if corpus.Neighbours == nil || corpus.Read == nil {
		return nil
	}
	var out []File
	fset := token.NewFileSet()
	for _, file := range corpus.Neighbours(dir) {
		content, ok := corpus.Read(file)
		if seen[file] || !ok {
			continue
		}
		tree, err := parser.ParseFile(fset, file, content, parser.ParseComments)
		if err == nil {
			out = append(out, File{Path: file, AST: tree})
		}
	}
	return out
}
