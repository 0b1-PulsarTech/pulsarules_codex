package generatedingit

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID                  = "generated-in-git"
	ParamGeneratedInGit = "generated_in_git"
	ParamAllow          = "allow"
	ParamGenerated      = "generated"
)

type Analyzer struct {
	repo     gitReader
	history  string
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer(repo gitReader, history string) *Analyzer {
	return &Analyzer{
		repo:     repo,
		history:  history,
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const configFile = ".pulsarules.yaml"
	cfg, problems := analyzer.schema.Decode(ctx.Params(ID))
	// Idle unless the policy generated_code: ci has set the param to false.
	if analyzer.repo == nil || cfg.isInGit {
		return nil
	}
	rules := cfg.rules()
	var findings []finding.Finding
	for _, problem := range problems {
		findings = append(findings, analyzer.reporter.At(configFile, 0, problem, "fix the param"))
	}
	if analyzer.history != "" {
		return append(findings, analyzer.judgeRange(rules)...)
	}
	// A merge stages the whole branch; its own commits were judged when they were made.
	if merging, err := analyzer.repo.IsMerging(); err != nil || merging {
		return findings
	}
	return append(
		findings,
		analyzer.report("staged changes", rules.stagedGenerated(ctx.ChangedFiles))...)
}

func (analyzer *Analyzer) report(label string, generated []string) []finding.Finding {
	if len(generated) == 0 {
		return nil
	}
	// No file on the finding: a generated file's own findings are suppressed by the pipeline.
	return []finding.Finding{analyzer.reporter.NewWithSuggestion(
		label+" carries generated files that CI produces: "+strings.Join(generated, ", "),
		"unstage them and let CI regenerate them, or list them under the allow param",
	)}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "generated-in-git",
		Summary:  "a generated file staged or committed when CI generates it",
		Severity: "error",
		Schema:   schema(),
	}
}
