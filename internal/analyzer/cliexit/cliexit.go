package cliexit

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "cli-exit-code"

type Analyzer struct {
	reporter finding.Reporter
	exits    map[language.ID]exits
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		exits:    vocabularies(),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	settings := readSettings(ctx.Params(ID))
	var findings []finding.Finding
	if ctx.Config != nil && len(ctx.ChangedFiles) > 0 {
		findings = append(findings, analyzer.invalid(settings)...)
	}
	return append(findings, ctx.EachUnit(
		syntax.CapCalls,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.WithTestSupport(settings.testSupport).IsTest || fc.Generated ||
				!settings.paths.Match(fc.Path) {
				return nil
			}
			return analyzer.checkFile(fc, file, settings.allowed)
		},
	)...)
}

func (analyzer *Analyzer) invalid(settings settings) []finding.Finding {
	findings := make([]finding.Finding, 0, len(settings.problems))
	for _, problem := range settings.problems {
		findings = append(
			findings,
			analyzer.reporter.At(
				"",
				0,
				problem,
				"fix the cli-exit-code params in the analysis config",
			),
		)
	}
	return findings
}

func (analyzer *Analyzer) checkFile(
	fc pass.FileChange, file *syntax.File, allowed map[int]bool,
) []finding.Finding {
	known, ok := analyzer.exits[file.Language]
	if !ok {
		return nil
	}
	var findings []finding.Finding
	for _, call := range file.Calls {
		name := known.nameOf(call)
		if name == "" || len(call.Args) != 1 || !call.Args[0].HasInt || allowed[call.Args[0].Int] {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path,
			call.Line,
			fmt.Sprintf("%s(%d) is outside the uniform CLI exit codes", name, call.Args[0].Int),
			"exit 0 on success, 1 on failure, 2 on a usage error",
		))
	}
	return findings
}
