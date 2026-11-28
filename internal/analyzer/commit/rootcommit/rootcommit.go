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
	reporter finding.Reporter
	notes    finding.Reporter
}

func NewAnalyzer(repo rootReader) *Analyzer {
	return &Analyzer{
		repo:     repo,
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
		notes:    finding.NewReporter(ID, finding.SeverityInfo, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	raw, isSet := ctx.Params(ID)[ParamRootSubject]
	want, isText := raw.(string)
	if isSet && raw != nil && !isText {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			ParamRootSubject+" must be a string", "fix the param in the user or private config",
		)}
	}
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
	return pass.Descriptor{ID: ID, Rule: ID, Params: []string{ParamRootSubject}}
}
