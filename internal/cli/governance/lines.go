package governance

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (cmd *Command) withLines(
	req governance.Request, repo *vcs.Repository,
) (governance.Request, error) {
	if !cmd.changedLines {
		return req, nil
	}
	lines, err := repo.ChangedLines()
	if err != nil {
		return req, fmt.Errorf("--changed-lines: %w", err)
	}
	req.Lines = &lines
	return req, nil
}
