package arch

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/importresolve"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func scriptLanguages() []language.ID {
	return []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		language.Dart,
	}
}

func isScriptFile(id language.ID) bool {
	return id == language.Python || id.IsScriptFamily()
}

func scriptFiles(ctx *pass.Context) ([]*syntax.File, importresolve.Index) {
	classifier := testfile.Defaults()
	var files []*syntax.File
	var paths []string
	for file := range ctx.RepoUnits(syntax.CapImports) {
		if !isScriptFile(file.Language) || classifier.IsTest(file.Path) {
			continue
		}
		files = append(files, file)
		paths = append(paths, file.Path)
	}
	return files, importresolve.New(paths, ctx.Sources.Read)
}

func addScriptEdges(ctx *pass.Context, graph *importGraph) {
	files, index := scriptFiles(ctx)
	for _, file := range files {
		if _, seen := graph.deps[file.Path]; !seen {
			graph.deps[file.Path] = nil
		}
		for _, imported := range file.Imports {
			dep, isResolved := index.Resolve(file.Path, file.Language, imported.Literal)
			if !isResolved || dep == file.Path {
				continue
			}
			link := edge{from: file.Path, to: dep}
			if !slices.Contains(graph.deps[file.Path], dep) {
				graph.deps[file.Path] = append(graph.deps[file.Path], dep)
				graph.sites[link] = importSite{file: file.Path, line: imported.Line}
			}
			if imported.TypeOnly || isPackageLevel(file, dep) {
				graph.soft[link] = true
				continue
			}
			graph.runtime[link] = true
		}
	}
}

func isPackageLevel(file *syntax.File, dep string) bool {
	return file.Language == language.Python && strings.HasSuffix(dep, "/__init__.py")
}

func (graph importGraph) runtimeDeps() depGraph {
	runtime := make(depGraph, len(graph.deps))
	for from, targets := range graph.deps {
		runtime[from] = slices.DeleteFunc(slices.Clone(targets), func(to string) bool {
			link := edge{from: from, to: to}
			// A type import is erased at compile time, and a from-import of a package may name a
			// submodule, so only a firm import closes a cycle.
			return graph.soft[link] && !graph.runtime[link]
		})
	}
	return runtime
}
