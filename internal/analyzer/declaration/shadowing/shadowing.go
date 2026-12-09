package shadowing

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID      = "shadowing"
	reuseID = "short-decl-reuse"

	needs = syntax.CapScopes
)

type Analyzer struct {
	reporters fileReporters
}

type fileReporters struct {
	shadow finding.Reporter
	reuse  finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporters: fileReporters{
		shadow: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		// The two findings share scope machinery but say opposite things.
		reuse: finding.NewReporter(reuseID, finding.SeverityWarning, finding.CatAST),
	}}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		return analyzer.judgeScopes(fc.Path, file.Scopes)
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "effective-go",
		Needs:    needs,
		Summary:  "an identifier that shadows an outer one, or a := that redeclares a name",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Dart, language.TypeScript, language.JavaScript,
			language.Svelte, language.Python,
		},
	}
}
