package errorflow

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (analyzer *Analyzer) checkFile(
	ctx *pass.Context, item scoped, cfg settings,
) []finding.Finding {
	path := slashPath(item.fc)
	lines := sourceLines(ctx, path)
	var findings []finding.Finding
	for _, thrown := range item.file.Throws {
		if thrown.Kind == syntax.ThrowPanic &&
			(item.fc.IsTest || item.file.Entry || thrown.Sanctioned) {
			continue
		}
		findings = append(findings, analyzer.checkThrow(path, lines, thrown, cfg)...)
	}
	for _, caught := range item.file.Catches {
		findings = append(findings, analyzer.checkCatch(path, caught, cfg)...)
	}
	for _, matcher := range item.file.Matchers {
		findings = append(findings, analyzer.reporters.matcher.At(
			path, matcher.Line, matcher.Name+" matcher",
			"assert on the returned error value instead of an exception matcher",
		))
	}
	if item.fc.IsTest {
		return findings
	}
	for _, empty := range item.file.NullResults {
		findings = append(findings, analyzer.reporters.result.At(
			path, empty.Line, "result with both value and error null",
			"exactly one of value and error must be non-null",
		))
	}
	return findings
}

func (analyzer *Analyzer) checkThrow(
	path string, lines []string, thrown syntax.Throw, cfg settings,
) []finding.Finding {
	reporter := analyzer.reporters.throw
	switch {
	case thrown.Kind == syntax.ThrowRethrow:
		return []finding.Finding{analyzer.reporters.rethrow.At(
			path, thrown.Line, thrown.Type, "return the error as a result instead of rethrowing it",
		)}
	case thrown.Kind == syntax.ThrowRaise && (cfg.neverThrow[thrown.Type] || cfg.domain[thrown.Type]):
		return []finding.Finding{reporter.At(
			path, thrown.Line, "throws "+thrown.Type, "return it in the result's error field",
		)}
	case isTagged(lines, thrown.Line, cfg.allowTags):
		return nil
	case thrown.Kind == syntax.ThrowPanic:
		return []finding.Finding{reporter.At(
			path, thrown.Line, "panic outside an entry point",
			"return an error, or tag the line above with `// panic: <invariant>`",
		)}
	case thrown.Kind == syntax.ThrowFramework:
		return []finding.Finding{reporter.At(
			path, thrown.Line, "framework throw without a tag",
			"tag the line above with the allow tag that names the framework contract",
		)}
	}
	return []finding.Finding{reporter.At(
		path, thrown.Line, "throw without a tag",
		"return the failure as a result, or tag the line above with the invariant it guards",
	)}
}

func (analyzer *Analyzer) checkCatch(
	path string, caught syntax.Catch, cfg settings,
) []finding.Finding {
	reporter := analyzer.reporters.catch
	if cfg.domain[caught.Type] {
		return []finding.Finding{
			reporter.At(
				path,
				caught.Line,
				"catches "+caught.Type,
				"a domain error travels in a result, never in an exception",
			),
		}
	}
	if cfg.edges[path] {
		return nil
	}
	return []finding.Finding{reporter.At(
		path, caught.Line, "catch outside the error edges",
		"convert the failure at a configured edge file, or add this file to the edges param",
	)}
}

func sourceLines(ctx *pass.Context, path string) []string {
	if ctx.Sources == nil {
		return nil
	}
	content, ok := ctx.Sources.Read(path)
	if !ok {
		return nil
	}
	return strings.Split(string(content), "\n")
}

func isTagged(lines []string, line int, tags []string) bool {
	for _, index := range []int{line - 1, line - 2} {
		if index < 0 || index >= len(lines) {
			continue
		}
		if slices.ContainsFunc(
			tags,
			func(tag string) bool { return strings.Contains(lines[index], tag) },
		) {
			return true
		}
	}
	return false
}

func (analyzer *Analyzer) staleEdges(
	ctx *pass.Context, files []scoped, cfg settings,
) []finding.Finding {
	analyzed := make(map[string]*syntax.File, len(files))
	for _, item := range files {
		analyzed[slashPath(item.fc)] = item.file
	}
	var findings []finding.Finding
	for _, path := range sortedKeys(cfg.edges) {
		file, isAnalyzed := analyzed[path]
		switch {
		case isAnalyzed && !catchesThirdParty(file, cfg.domain):
			findings = append(findings, analyzer.reporters.edge.At(
				path, 1, "listed as an error edge without a third-party catch",
				"drop the entry from the edges param",
			))
		case !isAnalyzed && ctx.Sources != nil && !exists(ctx, path):
			findings = append(findings, analyzer.reporters.edge.At(
				configFile, 0, fmt.Sprintf("error edge %s does not exist", path),
				"drop the entry from the edges param",
			))
		}
	}
	return findings
}

func exists(ctx *pass.Context, path string) bool {
	_, ok := ctx.Sources.Read(path)
	return ok
}

func catchesThirdParty(file *syntax.File, domain map[string]bool) bool {
	return slices.ContainsFunc(file.Catches, func(caught syntax.Catch) bool {
		return !domain[caught.Type]
	})
}
