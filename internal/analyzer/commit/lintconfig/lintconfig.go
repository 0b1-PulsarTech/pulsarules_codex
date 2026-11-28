package lintconfig

import (
	"cmp"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const ID = "lint-config-change"

type Analyzer struct {
	repo     stagedReader
	reporter finding.Reporter
}

func NewAnalyzer(repo stagedReader) *Analyzer {
	return &Analyzer{
		repo:     repo,
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatCommit),
	}
}

func (analyzer *Analyzer) Analyze(_ *pass.Context) []finding.Finding {
	if analyzer.repo == nil {
		return nil
	}
	// A merge stages the whole branch; its own commits were judged when they were made.
	if merging, err := analyzer.repo.IsMerging(); err != nil || merging {
		return nil
	}
	staged, err := analyzer.repo.StagedNumstat()
	if err != nil {
		return nil
	}
	var findings []finding.Finding
	for _, entry := range staged {
		if entry.Binary {
			continue
		}
		findings = append(findings, analyzer.judge(entry)...)
	}
	return findings
}

func (analyzer *Analyzer) judge(entry vcs.NumstatEntry) []finding.Finding {
	compare := comparator(path.Base(entry.Path))
	if compare == nil {
		return nil
	}
	after, err := analyzer.repo.Blob(vcs.Staged, entry.Path)
	if err != nil {
		return nil
	}
	// A path with no HEAD blob is a new file, so every entry it carries is an addition.
	before, _ := analyzer.repo.Blob(vcs.Head, cmp.Or(entry.OldPath, entry.Path))
	changes, err := compare(before, after)
	if err != nil {
		return nil
	}
	findings := make([]finding.Finding, 0, len(changes))
	for _, change := range changes {
		findings = append(findings, analyzer.reporter.At(
			entry.Path, 0, "lint configuration weakened: "+change,
			"state the reason in the commit body, or fix the code instead of excluding it",
		))
	}
	return findings
}

func comparator(base string) func(before, after string) ([]string, error) {
	switch strings.ToLower(base) {
	case ".golangci.yml", ".golangci.yaml":
		return golangciWeakened
	case ".pulsarules.yaml":
		return pulsarulesWeakened
	}
	return nil
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "lint-config-change"}
}
