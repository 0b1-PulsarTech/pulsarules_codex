package commitsize

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (analyzer *Analyzer) readHeaders(units []unit, cfg settings) []finding.Finding {
	// The header comes from the commit's own blob, so a range judges a commit as pre-commit did.
	refs := candidates(units, cfg)
	if len(refs) == 0 {
		return nil
	}
	heads, err := analyzer.repo.BlobHeads(refs)
	if err != nil {
		return []finding.Finding{analyzer.reporter.NewWithSuggestion(
			fmt.Sprintf("cannot read generated headers in %q: %v", scope(analyzer.history), err),
			"files are judged by the generated globs only",
		)}
	}
	for idx := range units {
		units[idx].flagged = generatedIn(units[idx], heads)
		units[idx].heads = headsOf(units[idx], heads)
	}
	return nil
}

func scope(history string) string {
	if history == "" {
		return "staged changes"
	}
	return history
}

func headsOf(each unit, heads map[vcs.BlobRef][]byte) map[string][]byte {
	byPath := map[string][]byte{}
	for _, file := range each.files {
		if head, found := heads[vcs.BlobRef{Commit: each.hash, Path: file.Path}]; found {
			byPath[file.Path] = head
		}
	}
	return byPath
}

func candidates(units []unit, cfg settings) []vcs.BlobRef {
	var refs []vcs.BlobRef
	for _, each := range units {
		for _, file := range each.files {
			isRead := file.Added > 0 || file.Deleted > 0 || isPureRename(file)
			if isRead && !cfg.exempt.Match(file.Path) && !cfg.generated.Match(file.Path) {
				refs = append(refs, vcs.BlobRef{Commit: each.hash, Path: file.Path})
			}
		}
	}
	return refs
}

func generatedIn(each unit, heads map[vcs.BlobRef][]byte) map[string]bool {
	flagged := map[string]bool{}
	for _, file := range each.files {
		head, found := heads[vcs.BlobRef{Commit: each.hash, Path: file.Path}]
		if found && lexer.IsGeneratedSource(head) {
			flagged[file.Path] = true
		}
	}
	return flagged
}
