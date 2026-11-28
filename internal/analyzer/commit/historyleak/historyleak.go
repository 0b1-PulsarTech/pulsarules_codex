package historyleak

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/commitrange"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID                = "history-leak"
	ParamPrivateTerms = "private_terms"

	maxBlobBytes   = 1 << 20
	maxHitsPerBlob = 10
)

type Analyzer struct {
	repo     source
	history  string
	reporter finding.Reporter
	notes    finding.Reporter
}

func NewAnalyzer(repo source, history string) *Analyzer {
	return &Analyzer{
		repo:     repo,
		history:  history,
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
		notes:    finding.NewReporter(ID, finding.SeverityInfo, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if analyzer.repo == nil {
		return nil
	}
	if !isStringList(ctx.Params(ID)[ParamPrivateTerms]) {
		return []finding.Finding{
			analyzer.reporter.NewWithSuggestion(
				ParamPrivateTerms+" must be a list of non-blank strings",
				"fix the param in the user or private config",
			),
		}
	}
	found := newScan(ctx)
	if found.idle() {
		return nil
	}
	rng, isExplicit := commitrange.Resolve(analyzer.history)
	commits, err := analyzer.repo.RangeMessages(rng)
	if err != nil {
		if !isExplicit {
			return nil
		}
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			// git's own text may quote a branch name, so only a fixed reason is shown.
			fmt.Sprintf("cannot read the history range %q (git failed)", rng),
			"pass a --range git can resolve, such as main..HEAD",
		)}
	}
	var findings []finding.Finding
	if note := analyzer.repo.RangeNote(rng); note != "" {
		findings = append(findings, analyzer.notes.New(note))
	}
	findings = append(findings, analyzer.messages(commits, found)...)
	return append(findings, analyzer.blobs(rng, found)...)
}

func (analyzer *Analyzer) messages(commits []vcs.Message, found scan) []finding.Finding {
	var findings []finding.Finding
	for _, commit := range commits {
		for _, field := range identityFields(commit) {
			if found.namesPrivate(field.value) {
				findings = append(findings, analyzer.reporter.NewWithSuggestion(
					fmt.Sprintf(
						"commit %s %s names a private term",
						short(commit.Hash),
						field.name,
					),
					"rewrite the identity before the commit is published",
				))
			}
		}
		if label, isHit := found.hit(commit.Text, ""); isHit {
			findings = append(findings, analyzer.reporter.NewWithSuggestion(
				fmt.Sprintf("commit %s message names %s", short(commit.Hash), label),
				"reword the commit before it is published",
			))
		}
	}
	return findings
}

type identityField struct{ name, value string }

func identityFields(commit vcs.Message) []identityField {
	return []identityField{
		{"author name", commit.AuthorName},
		{"author email", commit.AuthorEmail},
		{"committer name", commit.CommitterName},
		{"committer email", commit.CommitterEmail},
	}
}

func short(hash string) string {
	const shortHash = 7
	return hash[:min(len(hash), shortHash)]
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "history-leak", Params: []string{ParamPrivateTerms}}
}
