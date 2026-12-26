package pkgvars

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type File struct {
	Path string
	AST  *ast.File
}

type Package struct {
	types    map[string]bool
	errFuncs map[string]bool
	consts   map[string]bool
	assigned map[string]bool
	rebound  map[string]bool
	imported map[string]map[string]bool
}

func NewPackage(files []File) Package {
	pkg := Package{
		types:    make(map[string]bool),
		errFuncs: make(map[string]bool),
		consts:   make(map[string]bool),
		assigned: make(map[string]bool),
		rebound:  make(map[string]bool),
	}
	for _, file := range files {
		pkg.collectDecls(file.AST)
		if testfile.IsGoTest(file.Path) {
			pkg.collectMain(file.AST)
		}
	}
	return pkg
}

func (pkg Package) collectDecls(file *ast.File) {
	for _, decl := range file.Decls {
		switch typed := decl.(type) {
		case *ast.GenDecl:
			pkg.collectGen(typed)
		case *ast.FuncDecl:
			if isErrReturning(typed) {
				pkg.errFuncs[typed.Name.Name] = true
			}
			collectRebound(typed, pkg.rebound)
		}
	}
}

func (pkg Package) collectGen(gen *ast.GenDecl) {
	for _, spec := range gen.Specs {
		switch typed := spec.(type) {
		case *ast.TypeSpec:
			pkg.types[typed.Name.Name] = true
		case *ast.ValueSpec:
			if gen.Tok != token.CONST {
				continue
			}
			for _, name := range typed.Names {
				pkg.consts[name.Name] = true
			}
		}
	}
}

func (pkg Package) collectMain(file *ast.File) {
	for _, decl := range file.Decls {
		if fn, isFunc := decl.(*ast.FuncDecl); isFunc && isTestMain(fn) {
			collectAssigned(fn.Body, pkg.assigned)
		}
	}
}

type importedPackage struct {
	name     string
	errFuncs map[string]bool
}

type importIndex map[string]importedPackage

func newImportIndex(files map[packageKey][]File, wanted map[string]bool) importIndex {
	keys := make([]packageKey, 0, len(files))
	for key := range files {
		if wanted[key.dir] && !strings.HasSuffix(key.name, "_test") {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(left, right packageKey) int {
		return strings.Compare(left.name, right.name)
	})
	index := make(importIndex, len(wanted))
	for _, key := range keys {
		if _, taken := index[key.dir]; !taken {
			index[key.dir] = importedPackage{name: key.name, errFuncs: exportedErrFuncs(files[key])}
		}
	}
	return index
}

func exportedErrFuncs(files []File) map[string]bool {
	funcs := make(map[string]bool)
	for _, file := range files {
		if testfile.IsGoTest(file.Path) {
			continue
		}
		for _, decl := range file.AST.Decls {
			if fn, isFunc := decl.(*ast.FuncDecl); isFunc && isErrReturning(fn) {
				funcs[fn.Name.Name] = true
			}
		}
	}
	return funcs
}

func (index importIndex) errFuncsByName(ref moduleRef, file *ast.File) map[string]map[string]bool {
	out := make(map[string]map[string]bool)
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		dir, inModule := ref.dirOf(importPath)
		target, found := index[dir]
		if err != nil || !inModule || !found {
			continue
		}
		name := target.name
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name != "_" && name != "." {
			out[name] = target.errFuncs
		}
	}
	return out
}
