package identifier

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "naming"
	needs = syntax.CapNames | syntax.CapNameRoles | syntax.CapTypeDerived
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
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		return checkFile(fc, file, analyzer.reporter)
	})
}

func checkFile(
	fc pass.FileChange, file *syntax.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	// The sequential and noise rules need the whole file before any name is judged.
	checker := fileChecker{
		index: newFileIndex(file),
		route: isRouteComponent(fc.Path),
		emit: func(line int, msg, suggestion string) {
			findings = append(findings, reporter.At(fc.Path, line, msg, suggestion))
		},
	}

	checker.run()

	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "naming",
		Needs:    needs,
		Summary:  "numbered names, Hungarian notation and noise words",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}
