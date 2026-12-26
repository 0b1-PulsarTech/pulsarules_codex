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
	if slices.Contains(words, strings.ToLower(name)) {
		return true
	}
	if before, part, found := strings.CutLast(name, "_"); found {
		if slices.Contains(words, strings.ToLower(part)) {
			return !stdWord(before)
		}
		return false
	}
	for _, word := range words {
		suffix := strings.ToUpper(word[:1]) + word[1:]
		if !strings.HasSuffix(name, suffix) || len(name) <= len(suffix) {
			continue
		}
		return !stdWord(name[:len(name)-len(suffix)])
	}
	return false
}

func stdWord(prefix string) bool {
	if strings.EqualFold(prefix, "std") {
		return true
	}
	if _, last, found := strings.CutLast(prefix, "_"); found {
		return strings.EqualFold(last, "std")
	}
	for _, form := range []string{"Std", "STD"} {
		if strings.HasSuffix(prefix, form) &&
			(len(prefix) == len(form) || prefix[len(prefix)-len(form)-1] < 'A' ||
				prefix[len(prefix)-len(form)-1] > 'Z') {
			return true
		}
	}
	return false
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
