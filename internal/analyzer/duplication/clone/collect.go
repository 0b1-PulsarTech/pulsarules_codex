package clone

import (
	"fmt"
	"go/ast"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type site struct {
	file string
	dir  string
	name string
	line int
}

type group struct {
	sites []site
}

func (item group) packages() []string {
	dirs := make([]string, 0, len(item.sites))
	for _, found := range item.sites {
		if !slices.Contains(dirs, found.dir) {
			dirs = append(dirs, found.dir)
		}
	}
	slices.Sort(dirs)
	return dirs
}

func (item group) others(self site) []string {
	var rows []string
	for _, found := range item.sites {
		if found != self {
			rows = append(rows, fmt.Sprintf("%s:%d", found.file, found.line))
		}
	}
	slices.Sort(rows)
	return rows
}

func isSkippedName(name string) bool {
	return slices.Contains([]string{"Error", "String", "main", "init"}, name)
}

func collect(ctx *pass.Context, minStatements int, allowed []string) []group {
	index := ctx.GoPackages()
	byHash := map[string]*group{}
	var order []string
	for _, dir := range index.Dirs() {
		for _, file := range index.Files(dir) {
			if file.Syntax == nil || !isCandidateFile(ctx, file.Path) {
				continue
			}
			for _, fn := range candidates(file.Syntax, minStatements, allowed) {
				hash := fingerprint(fn)
				if byHash[hash] == nil {
					byHash[hash] = &group{}
					order = append(order, hash)
				}
				byHash[hash].sites = append(byHash[hash].sites, site{
					file: file.Path, dir: path.Dir(file.Path), name: fn.Name.Name,
					line: index.FileSet().Position(fn.Pos()).Line,
				})
			}
		}
	}
	groups := make([]group, 0, len(order))
	for _, hash := range order {
		groups = append(groups, *byHash[hash])
	}
	return groups
}

func candidates(file *ast.File, minStatements int, allowed []string) []*ast.FuncDecl {
	var funcs []*ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || isSkippedName(fn.Name.Name) ||
			slices.Contains(allowed, fn.Name.Name) || countStatements(fn.Body) < minStatements {
			continue
		}
		funcs = append(funcs, fn)
	}
	return funcs
}

func isCandidateFile(ctx *pass.Context, file string) bool {
	if ctx.TestClassifier.IsTest(file) || slices.Contains(strings.Split(file, "/"), "vendor") {
		return false
	}
	src, ok := ctx.Sources.Read(file)
	return ok && !lexer.IsGeneratedSource(src)
}
