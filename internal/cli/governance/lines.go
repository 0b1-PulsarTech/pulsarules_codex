package governance

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func (cmd *Command) bindLines(fs *flag.FlagSet) {
	fs.BoolVar(
		&cmd.changedLines,
		"changed-lines",
		false,
		"keep only findings on lines changed against HEAD, or against the branch base with "+
			"--scope changed (file-level findings stay)",
	)
	fs.StringVar(
		&cmd.base,
		"base",
		"",
		"with --scope changed, judge the commits since the merge base with `REV` "+
			"(default: the nearest trunk)",
	)
}

func (cmd *Command) checkBase(scope governance.Scope) error {
	if cmd.base != "" && (scope != governance.ScopeChanged || cmd.allFiles) {
		return fmt.Errorf("%w: --base needs --scope changed without --all-files", command.ErrUsage)
	}
	return nil
}

func (cmd *Command) withChanges(
	req governance.Request, repo *vcs.Repository,
) (governance.Request, vcs.Base, error) {
	var base vcs.Base
	readLines := repo.ChangedLines
	if req.Scope == governance.ScopeChanged && req.Files != governance.FileSetAll {
		var err error
		if req, base, err = cmd.sinceBase(req, repo); err != nil {
			return req, base, err
		}
		if base.Commit != "" {
			readLines = func() (vcs.ChangedLines, error) {
				return repo.ChangedLinesSince(base.Commit)
			}
		}
	}
	if !cmd.changedLines {
		return req, base, nil
	}
	lines, err := readLines()
	if err != nil {
		return req, base, fmt.Errorf("--changed-lines: %w", err)
	}
	req.Lines = &lines
	return req, base, nil
}

func (cmd *Command) sinceBase(
	req governance.Request, repo *vcs.Repository,
) (governance.Request, vcs.Base, error) {
	base, err := cmd.findBase(repo)
	readStatus := func() (vcs.Status, error) { return repo.StatusSince(base.Commit) }
	if cmd.base == "" && errors.Is(err, vcs.ErrNoBase) {
		readStatus = repo.WorktreeStatus
		var hasCommits bool
		if _, hasCommits, err = repo.HeadAuthorEpoch(); hasCommits {
			req.Gaps = append(
				req.Gaps,
				"the commits of this branch: no trunk was found to compare "+
					"with, pass --base REV",
			)
		}
	}
	if errors.Is(err, vcs.ErrNoBase) {
		return req, base, fmt.Errorf("%w: --base: %w", command.ErrUsage, err)
	}
	if err != nil {
		return req, base, fmt.Errorf("find the branch base: %w", err)
	}
	status, err := readStatus()
	if err != nil {
		return req, base, fmt.Errorf("read the branch changes: %w", err)
	}
	req.Status = &status
	return req, base, nil
}

func (cmd *Command) findBase(repo *vcs.Repository) (vcs.Base, error) {
	if cmd.base != "" {
		return repo.BaseOf(cmd.base)
	}
	return repo.TrunkBase()
}

func writeBase(out io.Writer, base vcs.Base) {
	if base.Commit == "" {
		return
	}
	_, _ = fmt.Fprintf(
		out, "governance: judging %d commit(s) since %s (%.12s) and the worktree\n",
		base.Commits, base.Ref, base.Commit,
	)
}
