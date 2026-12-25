package generatedingit

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (analyzer *Analyzer) judgeRange(cfg rules) []finding.Finding {
	commits, err := analyzer.repo.RangeCommits(analyzer.history)
	if err != nil {
		// An explicit range that cannot be read must not pass as a clean history.
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf("cannot read the history range %q: %v", analyzer.history, err),
			"pass a --range git can resolve, such as main..HEAD",
		)}
	}
	var findings []finding.Finding
	heads, err := analyzer.repo.BlobHeads(candidates(commits, cfg))
	if err != nil {
		findings = append(findings, analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf("cannot read generated headers in %q: %v", analyzer.history, err),
			"files are judged by the generated globs only",
		))
	}
	for _, commit := range commits {
		label := fmt.Sprintf("commit %s (%s)", shortHash(commit.Hash), commit.Subject)
		findings = append(
			findings,
			analyzer.report(label, cfg.committedGenerated(commit, heads))...)
	}
	return findings
}

func (cfg rules) committedGenerated(commit vcs.Commit, heads map[vcs.BlobRef][]byte) []string {
	var paths []string
	for _, file := range commit.Files {
		// A file with no added lines was deleted or emptied; nothing generated is committed.
		if file.Added == 0 {
			continue
		}
		ref := vcs.BlobRef{Commit: commit.Hash, Path: file.Path}
		head, isRead := heads[ref]
		isMarked := lexer.IsGeneratedSource(head)
		if cfg.generated.IsGenerated(file.Path, isRead, isMarked) && !cfg.allow.Match(file.Path) {
			paths = append(paths, file.Path)
		}
	}
	return paths
}

func candidates(commits []vcs.Commit, cfg rules) []vcs.BlobRef {
	var refs []vcs.BlobRef
	for _, commit := range commits {
		for _, file := range commit.Files {
			if file.Added > 0 && !cfg.generated.Decides(file.Path) &&
				!cfg.allow.Match(file.Path) {
				refs = append(refs, vcs.BlobRef{Commit: commit.Hash, Path: file.Path})
			}
		}
	}
	return refs
}

func shortHash(hash string) string {
	const shortLen = 7
	return hash[:min(len(hash), shortLen)]
}
