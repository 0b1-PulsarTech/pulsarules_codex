package tlsverify

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "tls-verify-off"
	needs = syntax.CapSettings | syntax.CapCalls | syntax.CapImports | syntax.CapComments
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		var findings []finding.Finding
		spec := language.ForExtension(fc.Extension).Comments
		report := func(line int, name string) {
			reason, isWaived := waiver().At(file, spec, line)
			if isWaived && reason.Reason != "" {
				return
			}
			if isWaived {
				findings = append(findings, analyzer.reporter.At(
					fc.Path, reason.Line,
					"pulsarules:unverified-tls marker has no stated reason",
					"add a reason after the marker, e.g. pulsarules:unverified-tls <reason>",
				))
				return
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				line,
				name+" turns certificate verification off",
				"keep verification on and add the private authority to the trust store; when the "+
					"peer cannot be verified by design, say why: //nolint:gosec // <why>, "+
					"# noqa: S501  # <why>, or pulsarules:unverified-tls <why>",
			))
		}
		for _, setting := range file.Settings {
			if isUnsafe(setting, file) {
				report(setting.Line, setting.Key)
			}
		}
		for _, call := range file.Calls {
			if call.Name == unverifiedContext {
				report(call.Line, call.Name)
			}
		}
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "security", Needs: needs,
		Schema:   pass.TestSupportSchema(),
		Summary:  "a client or context that turns certificate verification off",
		Severity: "error",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
