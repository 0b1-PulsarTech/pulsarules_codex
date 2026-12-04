package arch

import (
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity/dartsrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const dartNeeds = syntax.CapImports

func addDartEdges(ctx *pass.Context, graph *importGraph) {
	roots := dartRoots(ctx)
	for file := range ctx.RepoUnits(dartNeeds) {
		if file.Language != language.Dart || isDartTest(file.Path) {
			continue
		}
		// A library is the unit: a directory that imports its own child and is imported back
		// is ordinary Dart layout, not a cycle.
		pkg := file.Path
		if _, seen := graph.deps[pkg]; !seen {
			graph.deps[pkg] = nil
		}
		for _, imported := range file.Imports {
			uri := strings.Trim(imported.Literal, `'"`)
			dep, isResolved := dartsrc.Resolve(file.Path, uri, roots)
			if !isResolved || dep == pkg || slices.Contains(graph.deps[pkg], dep) {
				continue
			}
			graph.deps[pkg] = append(graph.deps[pkg], dep)
			graph.sites[edge{from: pkg, to: dep}] = importSite{file: file.Path, line: imported.Line}
		}
	}
}

func isDartTest(file string) bool {
	return strings.HasSuffix(file, "_test.dart") ||
		slices.Contains(strings.Split(file, "/"), "test")
}

func dartRoots(ctx *pass.Context) dartsrc.Roots {
	var pubspecs []string
	ctx.Sources.Walk(func(file, _ string) bool {
		if path.Base(file) == "pubspec.yaml" {
			pubspecs = append(pubspecs, file)
		}
		return true
	})
	return dartsrc.BuildRoots(pubspecs, func(file string) (string, error) {
		content, isRead := ctx.Sources.Read(file)
		if !isRead {
			return "", errors.New("file unreadable")
		}
		return string(content), nil
	})
}
