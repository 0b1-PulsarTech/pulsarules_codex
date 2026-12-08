package expiry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const (
	ID    = "suppression-expiry"
	needs = syntax.CapComments
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		spec := language.ForExtension(fc.Extension).Comments
		var findings []finding.Finding
		live := 0
		for _, comment := range file.Comments {
			body := lexer.CommentBody(comment.Text, spec)
			if !isSuppression(file.Language, body) {
				continue
			}
			switch judge(body, ctx.Now) {
			case verdictLive:
				live++
			case verdictExpired:
				findings = append(findings, analyzer.reporter.At(
					fc.Path, comment.Line, "the suppression expired on its until date",
					"fix what it silences, or move the until date with a new reason",
				))
			case verdictMalformed:
				findings = append(findings, analyzer.reporter.At(
					fc.Path, comment.Line, "the until date is not a valid YYYY-MM-DD date",
					"write until: YYYY-MM-DD",
				))
			case verdictNone:
			}
		}
		ctx.Waived.Add(live)
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "build", Needs: needs,
		Summary:  "a suppression whose until date has passed or is malformed",
		Severity: "warning",
		Schema:   pass.TestSupportSchema(),
		Languages: []language.ID{
			language.Go, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Dart,
		},
	}
}
