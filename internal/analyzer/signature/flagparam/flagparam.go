package flagparam

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "flag-parameter"
	needs = syntax.CapParamFlags | syntax.CapFunctions | syntax.CapResults | syntax.CapCalls
)

type repoFacts struct {
	declared map[signatureKey]bool
	literals map[literalSite]bool
}

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	opts, _ := schema().Decode(ctx.Params(ID))
	var repo *repoFacts
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(opts.testSupport).IsTest {
			return nil
		}
		if repo == nil {
			repo = &repoFacts{
				declared: declaredSignatures(ctx),
				literals: literalSites(ctx, opts.testSupport),
			}
		}
		return analyzer.checkFile(fc, file, repo)
	})
}

func (analyzer *Analyzer) checkFile(
	fc pass.FileChange, file *syntax.File, repo *repoFacts,
) []finding.Finding {
	var findings []finding.Finding
	for _, fn := range file.Functions {
		if fn.Test || fn.Example || fn.TestContainer || fn.Nested || repo.isDictated(file, fn) {
			continue
		}
		for _, flag := range fn.Flags {
			if flag.Named || !flag.Branch || !repo.literals[literalSite{
				signatureKey{file.Language, fn.Name, fn.Params}, flag.Pos,
			}] {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				flag.Line,
				fmt.Sprintf("bool parameter %q switches the behaviour of %s", flag.Name, fn.Name),
				"split into two named functions, or take a named enum the call site spells out",
			))
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "flag-arguments",
		Needs:     needs,
		Summary:   "a bool parameter that selects a branch and is passed a literal by a caller",
		Severity:  "warning",
		Schema:    schema(),
		ReadsRepo: true,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
