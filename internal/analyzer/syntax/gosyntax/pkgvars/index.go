package pkgvars

import (
	"go/ast"
	"go/token"
	"strings"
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
}

func NewPackage(files []File) Package {
	pkg := Package{
		types:    make(map[string]bool),
		errFuncs: make(map[string]bool),
		consts:   make(map[string]bool),
		assigned: make(map[string]bool),
	}
	for _, file := range files {
		pkg.collectDecls(file.AST)
		if IsTestFile(file.Path) {
			pkg.collectMain(file.AST)
		}
	}
	return pkg
}

func IsTestFile(file string) bool { return strings.HasSuffix(file, "_test.go") }

func (pkg Package) collectDecls(file *ast.File) {
	for _, decl := range file.Decls {
		switch typed := decl.(type) {
		case *ast.GenDecl:
			pkg.collectGen(typed)
		case *ast.FuncDecl:
			if isErrReturning(typed) {
				pkg.errFuncs[typed.Name.Name] = true
			}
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
