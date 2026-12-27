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
	ID               = "error-message-shape"
	paramProperNames = "proper_names"
	needs            = syntax.CapCalls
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
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		return analyzer.checkFile(fc.Path, file, names, cfg)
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
	path string, file *syntax.File, names map[string]bool, cfg settings,
) []finding.Finding {
	var findings []finding.Finding
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		if !errortypes.IsConstructorName(call) || !errortypes.IsErrorType(call.Name, names) {
			continue
		}
		arg, found := messageArg(call, file.Language)
		if !found {
			continue
		}
		message, hit := judgeShape(arg.Lead, arg.Trail, cfg.properNames)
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
		ID:        ID,
		Rule:      "errors",
		Summary:   "an error message that starts with a capital or ends with punctuation",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     needs,
		ReadsRepo: true,
		Languages: []language.ID{
			language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Dart,
		},
	}
}
