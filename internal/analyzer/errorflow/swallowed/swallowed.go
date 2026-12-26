package swallowed

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "swallowed-error"
	needs = syntax.CapSwallows
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		var findings []finding.Finding
		for _, swallow := range file.Swallows {
			if !isBroad(file.Language, swallow) || isExplained(swallow, file.Comments) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				swallow.Line,
				"the handler takes every error and drops it",
				"catch the type you expect, or return, report or raise the error; "+
					"when dropping it is right, say why in a comment inside the handler",
			))
		}
		return findings
	})
}

func isBroad(lang language.ID, swallow syntax.Swallow) bool {
	switch lang {
	case language.Python, language.Dart:
		return len(swallow.Types) == 0 || slices.ContainsFunc(swallow.Types, isRootType)
	}
	// TypeScript has no typed catch, so a default there may be the narrowest handler possible.
	return swallow.Kind == syntax.SwallowEmpty
}

func isRootType(name string) bool {
	switch name {
	case "Exception", "BaseException", "Object", "dynamic", "Error":
		return true
	}
	return false
}

func isExplained(swallow syntax.Swallow, comments []syntax.Comment) bool {
	return slices.ContainsFunc(comments, func(comment syntax.Comment) bool {
		return swallow.Line <= comment.Line && comment.Line <= swallow.EndLine &&
			isSentence(withoutDirectives(comment.Text))
	})
}

func withoutDirectives(text string) string {
	directives := []string{
		"noqa",
		"pragma:",
		"pragma no ",
		"type: ignore",
		"type:ignore",
		"nosec",
		"nosemgrep",
		"pylint:",
		"pyright:",
		"mypy:",
		"ruff:",
		"eslint-",
		"@ts-",
		"istanbul ignore",
		"c8 ignore",
		"v8 ignore",
	}
	var kept []string
	for part := range strings.SplitSeq(strings.ReplaceAll(text, "//", "#"), "#") {
		body := withoutLintIDs(strings.TrimLeft(part, "/* \t"))
		if slices.ContainsFunc(directives, func(prefix string) bool {
			return strings.HasPrefix(body, prefix)
		}) {
			_, reason, _ := strings.Cut(strings.ReplaceAll(body, " -- ", " - "), " - ")
			body = reason
		}
		kept = append(kept, body)
	}
	return strings.Join(kept, " ")
}

func withoutLintIDs(body string) string {
	for _, prefix := range []string{"ignore:", "ignore_for_file:"} {
		if rest, isIgnore := strings.CutPrefix(body, prefix); isIgnore {
			// A Dart lint id is snake_case, and prose after the same word is a reason.
			words := slices.DeleteFunc(strings.Fields(rest), func(word string) bool {
				return strings.Contains(word, "_")
			})
			return strings.Join(words, " ")
		}
	}
	return body
}

func isSentence(text string) bool {
	const minWords = 3
	count := 0
	for word := range strings.FieldsSeq(text) {
		if strings.ContainsFunc(word, unicode.IsLetter) {
			count++
		}
	}
	return count >= minWords
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "errors", Needs: needs,
		Schema:   pass.TestSupportSchema(),
		Summary:  "a handler that takes every error and drops it with no reason given",
		Severity: "warning",
		Languages: []language.ID{
			language.Python, language.TypeScript, language.JavaScript, language.Svelte,
			language.Dart,
		},
	}
}
