package rootcommit

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID               = "root-commit"
	ParamRootSubject = "root_subject"
)

type rootReader interface {
	RootSubjects() ([]string, error)
	IsShallow() (bool, error)
}

type Analyzer struct {
	repo     rootReader
	schema   pass.Schema[settings]
	reporter finding.Reporter
	notes    finding.Reporter
}

func NewAnalyzer(repo rootReader) *Analyzer {
	return &Analyzer{
		repo:     repo,
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
		notes:    finding.NewReporter(ID, finding.SeverityInfo, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	params := ctx.Params(ID)
	cfg, problems := analyzer.schema.Decode(params)
	// An explicit null is the same as an unset param.
	if len(problems) > 0 && params[ParamRootSubject] != nil {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			ParamRootSubject+" must be a string", "fix the param in the user or private config",
		)}
	}
	want := cfg.rootSubject
	if want == "" || analyzer.repo == nil {
		return nil
	}
	subjects, err := analyzer.repo.RootSubjects()
	if err != nil {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			"cannot read the root commits (git failed)", "fix the git error and retry",
		)}
	}
	if len(subjects) == 0 {
		return analyzer.hidden()
	}
	// Neither subject is printed: either may name a private project.
	var findings []finding.Finding
	for _, subject := range subjects {
		if subject != want {
			findings = append(findings, analyzer.reporter.NewWithSuggestion(
				"root commit subject does not match the configured value",
				"reword the root commit while the history is still private",
			))
		}
	}
	return findings
}

func (analyzer *Analyzer) hidden() []finding.Finding {
	// Nothing was judged: a shallow clone cuts the history before its root.
	shallow, err := analyzer.repo.IsShallow()
	if err != nil {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			"cannot read the shallow state (git failed)", "fix the git error and retry",
		)}
	}
	if !shallow {
		return nil
	}
	return []finding.Finding{analyzer.notes.New("shallow clone, root not visible")}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     ID,
		Summary:  "a root commit whose subject is not the configured one",
		Severity: "error, info when a shallow clone hides the root",
		Schema:   schema(),
	}
}

type settings struct {
	rootSubject string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Text(
			ParamRootSubject, "the one subject every root commit must carry; empty is off", "",
			func(cfg *settings, value string) { cfg.rootSubject = value },
		),
	)
}
