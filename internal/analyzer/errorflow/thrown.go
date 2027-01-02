package errorflow

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (analyzer *Analyzer) withoutEdges(
	ctx *pass.Context, files []scoped, opts options,
) []finding.Finding {
	var findings []finding.Finding
	for _, item := range files {
		if item.fc.IsTest || item.file.Entry {
			continue
		}
		path := slashPath(item.fc)
		warns := slices.Contains(opts.warnLanguages, string(item.file.Language))
		var lines []string
		for _, thrown := range item.file.Throws {
			hit, ok := analyzer.judgeThrow(path, item.file, thrown, warns)
			if !ok {
				continue
			}
			// The text is read only for a file that has something to excuse.
			if lines == nil {
				lines = sourceLines(ctx, path)
			}
			if !isTagged(lines, thrown.Line, opts.allowTags) {
				findings = append(findings, hit)
			}
		}
	}
	return findings
}

func (analyzer *Analyzer) judgeThrow(
	path string, file *syntax.File, thrown syntax.Throw, warns bool,
) (finding.Finding, bool) {
	if thrown.Kind == syntax.ThrowPanic && !thrown.Sanctioned {
		return analyzer.checkThrow(path, nil, thrown, settings{})[0], true
	}
	if thrown.Kind != syntax.ThrowRaise || thrown.Grade == "" ||
		thrown.Grade == syntax.ThrowFault || !canReturn(file, thrown.Line) {
		return finding.Finding{}, false
	}
	class := thrown.Type
	if thrown.Grade == syntax.ThrowGeneric {
		class = "a plain " + class
	}
	reporter := analyzer.reporters.thrownHint
	if warns && thrown.Grade == syntax.ThrowSpecific {
		reporter = analyzer.reporters.thrown
	}
	return reporter.At(
		path, thrown.Line, "throws "+class+" where the caller cannot see it",
		fixFor(file.Language),
	), true
}

func canReturn(file *syntax.File, line int) bool {
	var isInside bool
	for _, function := range file.Functions {
		if line < function.Line || line > function.BodyEnd {
			continue
		}
		if function.Kind == syntax.FuncConstructor || function.Override || function.Setter {
			return false
		}
		isInside = true
	}
	return isInside
}

func fixFor(lang language.ID) string {
	pair, mark := "`return [null, error]`", "//"
	switch lang {
	case language.Dart:
		pair = "`return (null, error)`"
	case language.Python:
		pair, mark = "`return None, error`", "#"
	}
	return "return it, " + pair + " or only the error when there is no value, and let the " +
		"caller check; if only a bug gets here tag the line above `" + mark +
		" panic: <why>`, if a library demands the throw `" +
		mark + " framework: <contract>`"
}
