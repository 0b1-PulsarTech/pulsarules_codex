package message

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type historyReader interface {
	RangeMessages(rng string) ([]vcs.Message, error)
}

func (analyzer *Analyzer) WithRange(repo historyReader, rng string) *Analyzer {
	analyzer.repo, analyzer.rng = repo, rng
	return analyzer
}

func (analyzer *Analyzer) judgeRange(
	ctx *pass.Context, window emojiWindowConfig,
) []finding.Finding {
	const shortHash = 7
	if analyzer.repo == nil || analyzer.rng == "" {
		return nil
	}
	commits, err := analyzer.repo.RangeMessages(analyzer.rng)
	if err != nil {
		return []finding.Finding{analyzer.unreadable()}
	}
	// Rewriting a finished commit is too much to ask for advice, so only the hard window stays.
	window.SoftWindow = 0
	var findings []finding.Finding
	var past trail
	for _, commit := range commits {
		past.advance(commit)
		// A hosting service writes the subject of a merge it makes, so the author cannot fix it.
		if commit.IsMerge {
			continue
		}
		lead := "commit " + commit.Hash[:min(len(commit.Hash), shortHash)] + ": "
		for _, hit := range analyzer.judge(ctx, draft{commit.Text, past.subjects, window}) {
			hit.Message = lead + hit.Message
			findings = append(findings, hit)
		}
	}
	return findings
}

func (analyzer *Analyzer) unreadable() finding.Finding {
	reporter := finding.NewReporter(ID, finding.SeverityError, finding.CatCommit)
	return reporter.NewWithSuggestion(
		// Git's own text may quote a branch name, so only a fixed reason is shown.
		fmt.Sprintf("cannot read the history range %q (git failed)", analyzer.rng),
		"pass a --range git can resolve, such as main..HEAD",
	)
}

type trail struct {
	last     vcs.Message
	subjects []string
}

func (past *trail) advance(commit vcs.Message) {
	last := past.last
	past.last = commit
	// A rebase changes what comes before the range, so only a direct child in it extends the subjects.
	if last.Hash == "" || commit.Parent != last.Hash || last.IsMerge {
		past.subjects = nil
		return
	}
	subject, _, _ := strings.Cut(last.Text, "\n")
	past.subjects = append(past.subjects, subject)
}
