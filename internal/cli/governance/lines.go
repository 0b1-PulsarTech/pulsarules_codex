package governance

import (
	"errors"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (cmd *Command) withChanges(
	req governance.Request, repo *vcs.Repository,
) (governance.Request, error) {
	readLines := repo.ChangedLines
	if req.Scope == governance.ScopeChanged && req.Files != governance.FileSetAll {
		base, err := repo.TrunkBase()
		if err != nil && !errors.Is(err, vcs.ErrNoBase) {
			return req, fmt.Errorf("find the branch base: %w", err)
		}
		// Without a trunk only the worktree is judged, as before the first commit.
		if err == nil {
			status, statusErr := repo.StatusSince(base)
			if statusErr != nil {
				return req, fmt.Errorf("read the branch changes: %w", statusErr)
			}
			req.Status = &status
			readLines = func() (vcs.ChangedLines, error) { return repo.ChangedLinesSince(base) }
		}
	}
	if !cmd.changedLines {
		return req, nil
	}
	lines, err := readLines()
	if err != nil {
		return req, fmt.Errorf("--changed-lines: %w", err)
	}
	req.Lines = &lines
	return req, nil
}
