package pkgvars

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type packageKey struct{ dir, name string }

type Packages struct {
	local   map[packageKey]Package
	imports importIndex
	modules map[string]moduleRef
}

func BuildPackages(corpus syntax.Corpus, parsed func(string) *ast.File) Packages {
	files := make(map[packageKey][]File)
	seen := make(map[string]bool, len(corpus.Sources))
	dirs := make(map[string]bool)
	imported := make(map[string]bool)
	finder := moduleFinder{read: corpus.Read, found: make(map[string]moduleRef)}
	if corpus.Module != nil {
		finder.fallback = corpus.Module()
	}
	modules := make(map[string]moduleRef)
	for _, source := range corpus.Sources {
		file := parsed(source.Path)
		if file == nil {
			continue
		}
		seen[source.Path] = true
		if hasVar(file) {
			srcDir := path.Dir(source.Path)
			dirs[srcDir] = true
			modules[srcDir] = finder.find(srcDir)
			for _, dir := range modules[srcDir].importedDirs(file) {
				dirs[dir] = true
				imported[dir] = true
			}
		}
		files = addFile(files, source.Path, file)
	}
	for dir := range dirs {
		for _, sibling := range neighbours(corpus, dir, seen) {
			files = addFile(files, sibling.Path, sibling.AST)
		}
	}
	local := make(map[packageKey]Package, len(files))
	for key, group := range files {
		local[key] = NewPackage(group)
	}
	return Packages{local: local, imports: newImportIndex(files, imported), modules: modules}
}

func (packages Packages) Fill(
	summary *syntax.File, fset *token.FileSet, file string, tree *ast.File,
) {
	dir := path.Dir(file)
	if tree == nil || !gomod.IsPackageDir(dir) {
		return
	}
	summary.Caps |= syntax.CapDeclarations
	pkg := packages.local[packageKey{dir: dir, name: tree.Name.Name}]
	pkg.imported = packages.imports.errFuncsByName(packages.modules[dir], tree)
	summary.Declarations = Collect(fset, file, tree, pkg)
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

type moduleRef struct{ root, path string }

type moduleFinder struct {
	read     func(string) ([]byte, bool)
	fallback string
	found    map[string]moduleRef
}

func (finder *moduleFinder) find(dir string) moduleRef {
	if ref, done := finder.found[dir]; done {
		return ref
	}
	ref := moduleRef{root: ".", path: finder.fallback}
	if finder.read != nil {
		if src, ok := finder.read(path.Join(dir, "go.mod")); ok && gomod.ModulePath(src) != "" {
			ref = moduleRef{root: dir, path: gomod.ModulePath(src)}
		} else if dir != "." && dir != "/" {
			ref = finder.find(path.Dir(dir))
		}
	}
	finder.found[dir] = ref
	return ref
}

func (ref moduleRef) dirOf(importPath string) (string, bool) {
	if ref.path == "" {
		return "", false
	}
	if importPath == ref.path {
		return ref.root, true
	}
	rel, ok := strings.CutPrefix(importPath, ref.path+"/")
	return path.Join(ref.root, rel), ok
}

func (ref moduleRef) importedDirs(file *ast.File) []string {
	var dirs []string
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if dir, ok := ref.dirOf(importPath); err == nil && ok {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}
