package forbiddencall

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID                = "forbidden-call"
	paramCalls        = "calls"
	paramAllowTests   = "allow_tests"
	needs             = syntax.CapCalls
	defaultSuggestion = "call the replacement the project's rules name"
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
	cfg, _ := schema().Decode(ctx.Params(ID))
	if len(cfg.calls) == 0 {
		return nil
	}
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest && cfg.isTestAllowed {
			return nil
		}
		return analyzer.checkFile(fc, file, cfg.calls)
	})
}

func (analyzer *Analyzer) checkFile(
	fc pass.FileChange, file *syntax.File, forbidden []banlist.Entry,
) []finding.Finding {
	var findings []finding.Finding
	globals := file.Language.GlobalObjects()
	for _, call := range file.Calls {
		idx := slices.IndexFunc(forbidden, func(entry banlist.Entry) bool {
			return !entry.Allows(fc.Path) && isCalled(entry.Name, call, globals)
		})
		if idx < 0 {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path,
			call.Line,
			"call to "+calleeOf(call)+" is forbidden in this project",
			cmp.Or(forbidden[idx].Message, defaultSuggestion),
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "a call to a callee the project forbids, with the replacement named",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
