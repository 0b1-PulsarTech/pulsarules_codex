package unawaited

import (
	"slices"
	"strings"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity/dartsrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/importresolve"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type Checker struct{ reporter finding.Reporter }

func New(analyzerID string) Checker {
	return Checker{reporter: finding.NewReporter(
		analyzerID+"/unawaited", finding.SeverityWarning, finding.CatAST,
	)}
}

func (checker Checker) Check(ctx *pass.Context) []finding.Finding {
	// The project index reads every file, so it is built only once a changed file needs it.
	index := sync.OnceValue(func() Project { return projectOf(ctx) })
	return ctx.EachUnit(Caps, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || !applies(file.Language) {
			return nil
		}
		var findings []finding.Finding
		for _, call := range file.Calls {
			if !call.IsStatement || !index().Unawaited(file, call) {
				continue
			}
			text := advice(file.Language)
			findings = append(findings, checker.reporter.At(
				fc.Path, call.Line, call.Name+text.defect, text.remedy,
			))
		}
		return findings
	})
}

func applies(lang language.ID) bool {
	return lang == language.Python || lang == language.Dart || lang.IsScriptFamily()
}

type wording struct{ defect, remedy string }

func advice(lang language.ID) wording {
	switch lang {
	case language.Python:
		return wording{
			defect: " is async and this call discards its coroutine, so it never runs",
			remedy: "await it, or keep the handle of asyncio.create_task or give it to a TaskGroup",
		}
	case language.Dart:
		return wording{
			defect: " returns a Future this statement discards, so its failure is lost",
			remedy: "await it, or wrap it in unawaited(...) with its own error handling",
		}
	}
	return wording{
		defect: " returns a promise this statement discards, so its failure is lost",
		remedy: "await it, or use void with a .catch of its own",
	}
}

func projectOf(ctx *pass.Context) Project {
	files := map[string]*syntax.File{}
	for file := range ctx.RepoUnits(Caps) {
		if applies(file.Language) {
			files[file.Path] = file
		}
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return NewProject(files, newResolver(ctx.Sources, paths))
}

type resolver struct {
	imports importresolve.Index
	roots   dartsrc.Roots
	read    reader
}

func newResolver(sources source.Provider, paths []string) resolver {
	read := reader(func(string) ([]byte, bool) { return nil, false })
	var roots dartsrc.Roots
	if sources != nil {
		read, roots = sources.Read, dartsrc.WorkspaceRoots(sources)
	}
	return resolver{imports: importresolve.New(paths, read), roots: roots, read: read}
}

func (modules resolver) Resolve(importer string, lang language.ID, literal string) (string, bool) {
	if lang == language.Dart {
		return dartsrc.Resolve(importer, strings.Trim(literal, `'"`), modules.roots)
	}
	target, isFound := modules.imports.Resolve(importer, lang, literal)
	if lang == language.Python && !strings.HasPrefix(literal, ".") {
		isFound = isFound && modules.read.rooted(importer, target, literal)
	}
	return target, isFound
}
