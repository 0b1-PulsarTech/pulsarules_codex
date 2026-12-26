package messageshape

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/errortypes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "error-message-shape"
	needs = syntax.CapCalls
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
	names := errorTypeNames(ctx)
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		return analyzer.checkFile(fc.Path, file, names)
	})
}

func errorTypeNames(ctx *pass.Context) map[string]bool {
	var files []*syntax.File
	for file := range ctx.RepoUnits(needs) {
		files = append(files, file)
	}
	return errortypes.ErrorTypeNames(files)
}

func (analyzer *Analyzer) checkFile(
	path string, file *syntax.File, names map[string]bool,
) []finding.Finding {
	var findings []finding.Finding
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		if !isConstructorName(call) || !errortypes.IsErrorType(call.Name, names) {
			continue
		}
		arg, found := messageArg(call, file.Language)
		if !found {
			continue
		}
		message, hit := judgeShape(arg.Lead, arg.Trail)
		if !hit {
			continue
		}
		const suggestion = "write it in lower case with no final punctuation, so it reads well inside another message"
		findings = append(findings, analyzer.reporter.At(path, call.Line, message, suggestion))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "errors",
		Summary:  "an error message that starts with a capital or ends with punctuation",
		Severity: "warning",
		Schema:   pass.TestSupportSchema(),
		Needs:    needs,
		Languages: []language.ID{
			language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Dart,
		},
	}
}
