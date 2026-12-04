package arch

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type moduleIndex struct {
	known  map[string]bool
	order  []string
	finder *pathalias.Finder
}

func scriptLanguages() []language.ID {
	return []language.ID{
		language.Python, language.TypeScript, language.JavaScript, language.Svelte, language.Dart,
	}
}

func isScriptFile(id language.ID) bool {
	return id != language.Dart && slices.Contains(scriptLanguages(), id)
}

func scriptFiles(ctx *pass.Context) ([]*syntax.File, moduleIndex) {
	classifier := testfile.Defaults()
	var files []*syntax.File
	index := moduleIndex{
		known:  map[string]bool{},
		finder: pathalias.NewFinder(ctx.Sources.Read),
	}
	for file := range ctx.RepoUnits(syntax.CapImports) {
		if !isScriptFile(file.Language) || classifier.IsTest(file.Path) {
			continue
		}
		files = append(files, file)
		index.known[file.Path] = true
		index.order = append(index.order, file.Path)
	}
	slices.Sort(index.order)
	return files, index
}

func addScriptEdges(ctx *pass.Context, graph *importGraph) {
	files, index := scriptFiles(ctx)
	for _, file := range files {
		if _, seen := graph.deps[file.Path]; !seen {
			graph.deps[file.Path] = nil
		}
		for _, imported := range file.Imports {
			dep, isResolved := index.resolve(file, imported)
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

func (index moduleIndex) resolve(file *syntax.File, imported syntax.Import) (string, bool) {
	literal := strings.Trim(imported.Literal, "'\"`")
	if file.Language == language.Python {
		return index.resolvePython(file.Path, literal)
	}
	switch {
	case strings.HasPrefix(literal, "."):
		return index.resolveTS(path.Join(path.Dir(file.Path), literal))
	case strings.HasPrefix(literal, "$lib/"):
		return index.resolveSuffix("src/lib/"+strings.TrimPrefix(literal, "$lib/"), tsCandidates)
	}
	return index.resolveAlias(file, literal)
}

func tsCandidates(base string) []string {
	trimmed := base
	for _, ext := range []string{".js", ".jsx", ".mjs"} {
		trimmed = strings.TrimSuffix(trimmed, ext)
	}
	exts := []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".svelte"}
	const variantsPerExt = 3
	candidates := make([]string, 0, 1+variantsPerExt*len(exts))
	candidates = append(candidates, base)
	for _, ext := range exts {
		candidates = append(candidates, trimmed+ext, base+ext, base+"/index"+ext)
	}
	return candidates
}

func (index moduleIndex) resolveTS(base string) (string, bool) {
	for _, candidate := range tsCandidates(base) {
		if index.known[candidate] {
			return candidate, true
		}
	}
	return "", false
}

func pythonCandidates(base string) []string {
	return []string{base + ".py", base + "/__init__.py"}
}

func (index moduleIndex) resolvePython(from, module string) (string, bool) {
	dots := len(module) - len(strings.TrimLeft(module, "."))
	rest := strings.ReplaceAll(strings.TrimLeft(module, "."), ".", "/")
	if dots == 0 {
		return index.resolveSuffix(rest, pythonCandidates)
	}
	base := path.Dir(from)
	for range dots - 1 {
		base = path.Dir(base)
	}
	for _, candidate := range pythonCandidates(path.Join(base, rest)) {
		if index.known[candidate] {
			return candidate, true
		}
	}
	return "", false
}

func (index moduleIndex) resolveSuffix(
	base string, candidates func(string) []string,
) (string, bool) {
	wanted := candidates(base)
	found := ""
	for _, name := range index.order {
		matches := slices.ContainsFunc(wanted, func(candidate string) bool {
			return name == candidate || strings.HasSuffix(name, "/"+candidate)
		})
		if !matches {
			continue
		}
		// Two files fit the same module path: the specifier is ambiguous, so no edge is drawn.
		if found != "" {
			return "", false
		}
		found = name
	}
	return found, found != ""
}
