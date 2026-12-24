package governance

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"

	delegated "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/formatdrift"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/prepush"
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

func (cmd *Command) bindPrePush(fs *flag.FlagSet) {
	fs.StringVar(
		&cmd.prePush,
		"pre-push",
		"",
		"judge the commits git's pre-push hook lists on stdin for `REMOTE`, instead of a "+
			"--scope or --range",
	)
}

func (cmd *Command) checkPrePush(scope governance.Scope) error {
	isNarrowed := scope != governance.ScopeFull || cmd.rng != "" || cmd.allFiles ||
		cmd.changedLines
	isOtherOutput := cmd.baseline.mode == baselineWrite || cmd.format == formatSARIF
	if cmd.prePush != "" && (isNarrowed || isOtherOutput) {
		return fmt.Errorf(
			"%w: --pre-push sets its own scope, range and files and only reports text",
			command.ErrUsage,
		)
	}
	return nil
}

func (cmd *Command) judgePush(
	refs io.Reader, run governanceRun, modules governance.ModuleScope,
) error {
	home := run.repo.Root()
	return prepush.Each(run.repo, cmd.prePush, refs, func(pushed prepush.Pushed) error {
		judged := run
		_, _ = fmt.Fprintf(os.Stderr,
			"governance: judging %d commit(s) the remote lacks, up to %.12s %s\n",
			pushed.Span.Commits, pushed.Span.Tip, pushed.Span.Branch)
		if pushed.Root() != home {
			judged.cfg = withoutBuildTools(run.cfg)
			_, _ = fmt.Fprintf(os.Stderr,
				"governance: golangci-lint, delegated commands and format-drift not run on "+
					"%.12s: they read the worktree, which differs from it\n", pushed.Span.Tip)
		}
		cmd.baseline.tree = pushed.Root()
		req := governance.Request{
			Scope: governance.ScopeHistory, Range: pushed.Span.Range(), Modules: modules,
		}
		return cmd.judge(judged, pushed, req)
	})
}

func withoutBuildTools(cfg *config.GovernanceConfig) *config.GovernanceConfig {
	// These three need the dependencies and generated files a scratch checkout does not have.
	narrowed := *cfg
	narrowed.Analyzers = map[string]pass.AnalyzerConfig{}
	maps.Copy(narrowed.Analyzers, cfg.Analyzers)
	for _, id := range []string{golangcilint.ID, delegated.ID, formatdrift.ID} {
		setting := narrowed.Analyzers[id]
		setting.Enabled = false
		narrowed.Analyzers[id] = setting
	}
	return &narrowed
}
