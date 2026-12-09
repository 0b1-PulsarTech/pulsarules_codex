package arch

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type edge struct {
	from string
	to   string
}

type importSite struct {
	file string
	line int
}

type importGraph struct {
	deps    depGraph
	sites   map[edge]importSite
	soft    map[edge]bool
	runtime map[edge]bool
}

func newImportGraph() importGraph {
	return importGraph{
		deps: make(depGraph), sites: make(map[edge]importSite),
		soft: make(map[edge]bool), runtime: make(map[edge]bool),
	}
}

func goFiles(ctx *pass.Context) []*syntax.File {
	var files []*syntax.File
	for file := range ctx.RepoUnits(syntax.CapHeader) {
		dir, name := path.Split(file.Path)
		if file.Language == language.Go && !strings.HasSuffix(name, "_test.go") &&
			!file.BuildIgnored && !gomod.IsHiddenName(name) &&
			gomod.IsPackageDir(path.Clean(dir)) {
			files = append(files, file)
		}
	}
	slices.SortFunc(files, func(left, right *syntax.File) int {
		return strings.Compare(left.Path, right.Path)
	})
	return files
}

func addGoEdges(ctx *pass.Context, graph *importGraph, modulePath string) {
	for _, file := range goFiles(ctx) {
		pkg := packageImport(modulePath, path.Dir(file.Path))
		if _, seen := graph.deps[pkg]; !seen {
			graph.deps[pkg] = nil
		}
		for _, imported := range file.Imports {
			dep := strings.Trim(imported.Literal, `"`)
			if !isLocal(modulePath, dep) || slices.Contains(graph.deps[pkg], dep) {
				continue
			}
			graph.deps[pkg] = append(graph.deps[pkg], dep)
			graph.sites[edge{from: pkg, to: dep}] = importSite{file: file.Path, line: imported.Line}
		}
	}
}

func packageImport(modulePath, dir string) string {
	if dir == "." {
		return modulePath
	}
	return modulePath + "/" + dir
}

func isLocal(modulePath, importPath string) bool {
	return importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/")
}
