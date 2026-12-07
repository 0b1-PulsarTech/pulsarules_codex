package commitauthor

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID                 = "commit-author"
	ParamExpectedEmail = "expected_email"
)

type identityReader interface {
	RangeMessages(rng string) ([]vcs.Message, error)
	AuthorEmail() (string, error)
	CommitterEmail() (string, error)
	IsMerging() (bool, error)
	StagedNumstat() ([]vcs.NumstatEntry, error)
}

type Analyzer struct {
	repo     identityReader
	history  string
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer(repo identityReader, history string) *Analyzer {
	return &Analyzer{
		repo:     repo,
		history:  history,
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	want, problem := analyzer.expected(ctx)
	if problem != nil {
		return []finding.Finding{*problem}
	}
	if want == "" || analyzer.repo == nil {
		return nil
	}
	if analyzer.history != "" {
		return analyzer.judgeRange(want)
	}
	return analyzer.judgeCommit(ctx, want)
}

func (analyzer *Analyzer) expected(ctx *pass.Context) (string, *finding.Finding) {
	params := ctx.Params(ID)
	cfg, problems := analyzer.schema.Decode(params)
	// An explicit null is the same as an unset param.
	if len(problems) > 0 && params[ParamExpectedEmail] != nil {
		hit := analyzer.reporter.NewWithSuggestion(
			ParamExpectedEmail+" must be a string", "fix the param in the user or private config",
		)
		return "", &hit
	}
	return cfg.expectedEmail, nil
}

func (analyzer *Analyzer) judgeCommit(ctx *pass.Context, want string) []finding.Finding {
	// A merge in progress is not judged: its commits were judged when they were made.
	if merging, err := analyzer.repo.IsMerging(); err != nil || merging {
		return nil
	}
	// The commit-msg hook only runs for a real commit, even an empty one; otherwise the
	// identity matters only while something is staged.
	if ctx.CommitMsg == "" {
		if staged, err := analyzer.repo.StagedNumstat(); err != nil || len(staged) == 0 {
			return nil
		}
	}
	// Silent on an unreadable identity: git itself refuses a commit without one.
	var findings []finding.Finding
	author, err := analyzer.repo.AuthorEmail()
	if err == nil && !strings.EqualFold(author, want) {
		findings = append(findings, analyzer.mismatch("author email"))
	}
	committer, err := analyzer.repo.CommitterEmail()
	if err == nil && !strings.EqualFold(committer, want) {
		findings = append(findings, analyzer.mismatch("committer email"))
	}
	return findings
}

func (analyzer *Analyzer) judgeRange(want string) []finding.Finding {
	commits, err := analyzer.repo.RangeMessages(analyzer.history)
	if err != nil {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			// git's own text may quote a branch name, so only a fixed reason is shown.
			fmt.Sprintf("cannot read the history range %q (git failed)", analyzer.history),
			"pass a --range git can resolve, such as main..HEAD",
		)}
	}
	const shortHash = 7
	var findings []finding.Finding
	for _, commit := range commits {
		lead := "commit " + commit.Hash[:min(len(commit.Hash), shortHash)]
		if !strings.EqualFold(commit.Author.Email, want) {
			findings = append(findings, analyzer.mismatch(lead+" author email"))
		}
		if !strings.EqualFold(commit.Committer.Email, want) {
			findings = append(findings, analyzer.mismatch(lead+" committer email"))
		}
	}
	return findings
}

func (analyzer *Analyzer) mismatch(label string) finding.Finding {
	// Neither email is printed: a work address is a natural private term.
	return analyzer.reporter.NewWithSuggestion(
		label+" does not match the configured value",
		"set user.email, and rewrite the commit if it is already made",
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     ID,
		Summary:  "a commit author or committer email that is not the configured one",
		Severity: "error",
		Schema:   schema(),
	}
}

type settings struct {
	expectedEmail string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Text(
			ParamExpectedEmail, "the one email every commit must carry; empty is off", "",
			func(cfg *settings, value string) { cfg.expectedEmail = value },
		),
	)
}
