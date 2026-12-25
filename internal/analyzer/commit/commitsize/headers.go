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
		units[idx].heads, units[idx].previousHeads = headsOf(units[idx], heads)
		units[idx].flagged = generatedIn(units[idx].heads)
	}
	return nil
}

func scope(history string) string {
	if history == "" {
		return "staged changes"
	}
	return history
}

func isDeleted(file vcs.NumstatEntry) bool {
	return file.Added == 0 && file.Deleted > 0
}

func previousRef(each unit, path string) vcs.BlobRef {
	if each.hash == "" {
		return vcs.BlobRef{Commit: "HEAD", Path: path}
	}
	return vcs.BlobRef{Commit: each.hash + "^", Path: path}
}

func headFor(each unit, file vcs.NumstatEntry, heads map[vcs.BlobRef][]byte) (
	head []byte, isPrevious, found bool,
) {
	ref := vcs.BlobRef{Commit: each.hash, Path: file.Path}
	if own, ok := heads[ref]; ok {
		return own, false, true
	}
	if isDeleted(file) {
		prior, ok := heads[previousRef(each, file.Path)]
		return prior, true, ok
	}
	return nil, false, false
}

func headsOf(each unit, heads map[vcs.BlobRef][]byte) (map[string][]byte, map[string]bool) {
	byPath := map[string][]byte{}
	previousHeads := map[string]bool{}
	for _, file := range each.files {
		head, isPrevious, found := headFor(each, file, heads)
		if !found {
			continue
		}
		byPath[file.Path] = head
		if isPrevious {
			previousHeads[file.Path] = true
		}
	}
	return byPath, previousHeads
}

func candidates(units []unit, cfg settings) []vcs.BlobRef {
	var refs []vcs.BlobRef
	for _, each := range units {
		for _, file := range each.files {
			isRead := file.Added > 0 || file.Deleted > 0 || isPureRename(file)
			if !isRead || cfg.exempt.Match(file.Path) || cfg.generated.Decides(file.Path) {
				continue
			}
			refs = append(refs, vcs.BlobRef{Commit: each.hash, Path: file.Path})
			if isDeleted(file) {
				refs = append(refs, previousRef(each, file.Path))
			}
		}
	}
	return refs
}

func generatedIn(heads map[string][]byte) map[string]bool {
	flagged := map[string]bool{}
	for path, head := range heads {
		if lexer.IsGeneratedSource(head) {
			flagged[path] = true
		}
	}
	return flagged
}
