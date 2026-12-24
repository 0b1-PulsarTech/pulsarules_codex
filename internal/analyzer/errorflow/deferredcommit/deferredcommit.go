package deferredcommit

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "deferred-commit"
	needs = syntax.CapDeferredCommits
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
		findings := make([]finding.Finding, 0, len(file.DeferredCommits))
		for _, commit := range file.DeferredCommits {
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				commit.Line,
				"a deferred commit keyed on the error also runs on a panic, while the error is still nil",
				advice(commit),
			))
		}
		return findings
	})
}

func advice(commit syntax.DeferredCommit) string {
	// A second call on such a finisher is rarely safe, so "rollback first" would break it.
	if commit.PassesError {
		return "settle it in a function deferred directly, as in defer scope.Settle(&err), " +
			"that recovers, rolls back and panics again"
	}
	return "defer the rollback and commit explicitly as the last step of the success path"
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "transactions",
		Summary:   "a commit in a defer that only the named error selects, which a panic also reaches",
		Severity:  "warning",
		Schema:    pass.TestSupportSchema(),
		Needs:     needs,
		Languages: []language.ID{language.Go},
	}
}
