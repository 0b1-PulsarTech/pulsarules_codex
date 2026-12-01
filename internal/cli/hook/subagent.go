package hook

import (
	"os"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (gov governor) subagentReview(
	catalog func() (*emoji.Catalog, error),
) func(dir, projectDir string) review.Findings {
	return func(dir, projectDir string) review.Findings {
		resolved := resolveCatalog(catalog)
		if resolved == nil {
			return review.Findings{}
		}
		return gov.subagent(dir, projectDir, resolved)
	}
}

func resolveCatalog(catalog func() (*emoji.Catalog, error)) *emoji.Catalog {
	if catalog == nil {
		return nil
	}
	resolved, err := catalog()
	if err != nil {
		printHookError(os.Stderr, "get emoji catalog", err)
		return nil
	}
	return resolved
}

func (gov governor) subagent(dir, projectDir string, catalog *emoji.Catalog) review.Findings {
	repo, err := openWork(dir, projectDir)
	if err != nil {
		return review.Findings{}
	}
	// The base is the nearest of the merge bases with the main checkout and the default branch,
	// so an agent that committed is still checked and stale history is not; in the main
	// checkout itself it stays HEAD.
	base := "HEAD"
	if mainRepo, mainErr := vcs.Open(projectDir); mainErr == nil && mainRepo.Root() != repo.Root() {
		if nearest, baseErr := repo.NearestBase(mainRepo); baseErr == nil {
			base = nearest
		}
	}
	status, lines, err := sinceBase(repo, base)
	if err != nil || status.IsClean() {
		return review.Findings{}
	}
	return summarize(gov.analyze(repo, governance.Request{
		Scope: governance.ScopeChanged, Status: &status, Files: governance.FileSetChanged,
		Lines: &lines,
	}, catalog))
}

func openWork(dir, projectDir string) (*vcs.Repository, error) {
	// A cwd in another repository must not be judged by this project's mode.
	if vcs.SameRepository(dir, projectDir) {
		if repo, err := vcs.Open(dir); err == nil {
			return repo, nil
		}
	}
	return vcs.Open(projectDir)
}

func sinceBase(repo *vcs.Repository, base string) (vcs.Status, vcs.ChangedLines, error) {
	status, err := repo.WorktreeStatus()
	if err != nil {
		return vcs.Status{}, nil, err
	}
	if base == "HEAD" {
		lines, linesErr := repo.ChangedLines()
		return status, lines, linesErr
	}
	committed, err := repo.ChangesSince(base)
	if err != nil {
		return vcs.Status{}, nil, err
	}
	status.Changes = withCommitted(status.Changes, committed)
	lines, err := repo.ChangedLinesSince(base)
	return status, lines, err
}

func withCommitted(dirty, committed []vcs.Change) []vcs.Change {
	merged := slices.Clone(dirty)
	for _, change := range committed {
		listed := slices.ContainsFunc(dirty, func(have vcs.Change) bool {
			return have.Path == change.Path
		})
		if !listed {
			merged = append(merged, change)
		}
	}
	return merged
}

func summarize(report findings.Report) review.Findings {
	text, total := governanceBlock(report)
	fatal := 0
	for _, hit := range report.Findings {
		if hit.Severity == finding.SeverityError {
			fatal++
		}
	}
	return review.Findings{Text: text, Errors: fatal, Total: total}
}
