package commitsize

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type numstatReader interface {
	StagedNumstat() ([]vcs.NumstatEntry, error)
	IsMerging() (bool, error)
	RangeCommits(rng string) ([]vcs.Commit, error)
	BlobHeads(refs []vcs.BlobRef) (map[vcs.BlobRef][]byte, error)
}

type Analyzer struct {
	repo     numstatReader
	history  string
	reporter finding.Reporter
}

var _ pass.Analyzer = (*Analyzer)(nil)

func NewAnalyzer(repo numstatReader, history string) *Analyzer {
	return &Analyzer{
		repo:     repo,
		history:  history,
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatCommit),
	}
}

type unit struct {
	label   string
	hash    string
	files   []vcs.NumstatEntry
	flagged map[string]bool
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const configFile = ".pulsarules.yaml"
	if analyzer.repo == nil {
		return nil
	}
	pending, findings := analyzer.units(ctx)
	if len(pending) == 0 {
		return findings
	}
	cfg := readSettings(ctx.Params(ID))
	for _, problem := range cfg.problems {
		findings = append(
			findings, analyzer.reporter.At(configFile, 0, problem, "fix the commit-size param"),
		)
	}
	if analyzer.history != "" {
		findings = append(findings, analyzer.readHeaders(pending, cfg)...)
	}
	for _, each := range pending {
		findings = append(
			findings,
			analyzer.judge(each, cfg.measure(each.files, each.flagged), cfg)...)
	}
	return findings
}

func (analyzer *Analyzer) units(ctx *pass.Context) ([]unit, []finding.Finding) {
	// Silent on an unreadable repo: a size rule must not fail the run because git was unavailable.
	if analyzer.history == "" {
		// A merge stages the whole branch; its own commits were judged when they were made.
		if merging, mergeErr := analyzer.repo.IsMerging(); mergeErr != nil || merging {
			return nil, nil
		}
		staged, err := analyzer.repo.StagedNumstat()
		if err != nil || len(staged) == 0 {
			return nil, nil
		}
		flagged := make(map[string]bool, len(ctx.ChangedFiles))
		for _, file := range ctx.ChangedFiles {
			flagged[file.Path] = file.Generated
		}
		return []unit{{label: "staged changes", files: staged, flagged: flagged}}, nil
	}
	commits, err := analyzer.repo.RangeCommits(analyzer.history)
	if err != nil {
		// An explicit range that cannot be read must not pass as a clean history.
		return nil, []finding.Finding{analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf("cannot read the history range %q: %v", analyzer.history, err),
			"pass a --range git can resolve, such as main..HEAD",
		)}
	}
	perCommit := make([]unit, 0, len(commits))
	for _, commit := range commits {
		label := fmt.Sprintf("commit %s (%s)", shortHash(commit.Hash), commit.Subject)
		perCommit = append(perCommit, unit{label: label, hash: commit.Hash, files: commit.Files})
	}
	return perCommit, nil
}

func shortHash(hash string) string {
	const shortLen = 7
	return hash[:min(len(hash), shortLen)]
}

func (analyzer *Analyzer) judge(each unit, got tally, cfg settings) []finding.Finding {
	var findings []finding.Finding
	if got.handLines > cfg.maxAdded {
		message := fmt.Sprintf(
			"%s: %d hand-written lines added, max %d", each.label, got.handLines, cfg.maxAdded,
		)
		if got.generatedLines > 0 {
			message += fmt.Sprintf(" (%d generated lines not counted)", got.generatedLines)
		}
		findings = append(findings, analyzer.reporter.NewWithSuggestion(
			message, fmt.Sprintf("split it into commits of at most %d added lines", cfg.maxAdded),
		))
	}
	if len(got.generatedFiles) == 0 {
		return findings
	}
	if !cfg.isCommitted {
		return append(findings, analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf(
				"%s stages generated files: %s", each.label, strings.Join(got.generatedFiles, ", "),
			),
			"regenerate them in CI instead of committing them",
		))
	}
	if !cfg.isMixedOK && len(got.handFiles) > 0 {
		findings = append(findings, analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf(
				"%s mixes %d generated and %d hand-written file(s)",
				each.label, len(got.generatedFiles), len(got.handFiles),
			),
			"commit the generated code on its own",
		))
	}
	return findings
}
