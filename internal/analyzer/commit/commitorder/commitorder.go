package commitorder

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const (
	ID              = "commit-order"
	ParamAutomation = "automation"
	ParamRange      = "range"
)

type rangeReader interface {
	RangeCommits(rng string) ([]vcs.Commit, error)
}

type Analyzer struct {
	repo     rangeReader
	history  string
	schema   pass.Schema[settings]
	reporter finding.Reporter
	failures finding.Reporter
}

var _ pass.Analyzer = (*Analyzer)(nil)

func NewAnalyzer(repo rangeReader, history string) *Analyzer {
	return &Analyzer{
		repo:     repo,
		history:  history,
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityInfo, finding.CatCommit),
		failures: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const configFile = ".pulsarules.yaml"
	if analyzer.repo == nil {
		return nil
	}
	cfg, decodeProblems := analyzer.schema.Decode(ctx.Params(ID))
	rng := cmp.Or(analyzer.history, cfg.rng)
	isExplicit := rng != ""
	if !isExplicit {
		rng = "@{upstream}..HEAD"
	}
	commits, err := analyzer.repo.RangeCommits(rng)
	if err != nil {
		// Only the default range may stay silent: a branch with no upstream has nothing to order.
		if !isExplicit {
			return nil
		}
		return []finding.Finding{analyzer.failures.NewWithSuggestion(
			fmt.Sprintf("cannot read the history range %q: %v", rng, err),
			"pass a --range git can resolve, such as main..HEAD",
		)}
	}
	automation := cfg.automation
	var findings []finding.Finding
	for _, problem := range slices.DeleteFunc(decodeProblems, isRangeProblem) {
		findings = append(
			findings, analyzer.reporter.At(configFile, 0, problem, "fix the automation param"),
		)
	}
	for idx, commit := range commits {
		// A scaffold root commit has no code before it to be ordered after.
		if commit.IsRoot || !anyPath(commit, automation.Match) {
			continue
		}
		if later, found := firstTouching(commits[idx+1:], automation); found {
			findings = append(findings, analyzer.late(commit, later))
		}
	}
	return findings
}

func (analyzer *Analyzer) late(automationCommit, later vcs.Commit) finding.Finding {
	return analyzer.reporter.NewWithSuggestion(
		fmt.Sprintf(
			"%s touches automation files but %s changes other paths after it",
			describe(automationCommit), describe(later),
		),
		"move automation and agent files into the last commits of the range",
	)
}

func firstTouching(commits []vcs.Commit, automation pass.Globs) (vcs.Commit, bool) {
	for _, commit := range commits {
		if anyPath(commit, func(path string) bool { return !automation.Match(path) }) {
			return commit, true
		}
	}
	return vcs.Commit{}, false
}

func anyPath(commit vcs.Commit, wanted func(path string) bool) bool {
	for _, file := range commit.Files {
		if wanted(file.Path) || (file.OldPath != "" && wanted(file.OldPath)) {
			return true
		}
	}
	return false
}

func describe(commit vcs.Commit) string {
	const shortLen = 7
	return fmt.Sprintf(
		"commit %s (%s)",
		commit.Hash[:min(len(commit.Hash), shortLen)],
		commit.Subject,
	)
}
