package errortextmatch

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "error-text-match"
	needs = syntax.CapErrorTexts
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		const (
			message = "error is matched by its message text"
			advice  = "match by kind (a sentinel, a type or a code), because the text can change"
		)
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		findings := make([]finding.Finding, 0, len(file.ErrorTexts))
		for _, matched := range file.ErrorTexts {
			if strings.TrimSpace(matched.Text) == "" || !isErrorMatch(file.Language, matched) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path, matched.Line, message, advice,
			))
		}
		return findings
	})
}

func isErrorMatch(lang language.ID, matched syntax.ErrorText) bool {
	if lang == language.Go || matched.Caught {
		return true
	}
	return errorWord(lastName(matched.Source))
}

func lastName(source string) string {
	if _, last, found := strings.CutLast(source, "."); found {
		return last
	}
	return source
}

func errorWord(name string) bool {
	if name == "" {
		return false
	}
	words := []string{"err", "error", "exc", "exception"}
	lower := strings.ToLower(name)
	if slices.Contains(words, lower) {
		return true
	}
	if _, part, found := strings.CutLast(name, "_"); found {
		return errorExact(part, words)
	}
	for _, word := range words {
		suffix := strings.ToUpper(word[:1]) + word[1:]
		if strings.HasSuffix(name, suffix) && len(name) > len(suffix) {
			return true
		}
	}
	return false
}

func errorExact(part string, words []string) bool {
	return slices.Contains(words, strings.ToLower(part))
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "errors",
		Summary:  "an error matched by its message text instead of by its kind",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Dart,
		},
	}
}
