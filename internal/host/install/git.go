package install

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/agentslink"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/githook"
)

func Git(dir string, gitHooks []string, options githook.Options) (report.Report, error) {
	rpt, err := installGit(dir, gitHooks, options)
	if err != nil {
		return rpt, fmt.Errorf("install git: %w", err)
	}
	return rpt, nil
}

func UninstallGit(dir string) (report.Report, error) {
	rpt, err := uninstallGit(dir)
	if err != nil {
		return rpt, fmt.Errorf("uninstall git: %w", err)
	}
	return rpt, nil
}

func installGit(
	dir string, gitHooks []string, options githook.Options,
) (report.Report, error) {
	// Pass gitHooks verbatim: the default lives only on --git-hooks.
	ledger, err := githook.Install(dir, gitHooks, options)
	if err != nil {
		return report.Report{}, fmt.Errorf("install git hooks: %w", err)
	}
	rpt := ledger.Report()
	if len(gitHooks) == 0 {
		return rpt, nil
	}
	rpt.Note("installed git hooks: %s", strings.Join(gitHooks, ","))
	isActive, err := githook.InstallConfigHook(dir)
	switch {
	case errors.Is(err, vcs.ErrNoRepository):
	case err != nil:
		rpt.Warn("new worktrees are not linked: %v", err)
	case !isActive:
		rpt.Warn("this git ignores hooks from config; run link-agents after each worktree add")
	}
	return rpt, nil
}

func uninstallGit(dir string) (report.Report, error) {
	res, err := githook.Uninstall(dir)
	var rpt report.Report
	if err == nil && len(res.Removed) > 0 {
		rpt.Note("removed git hooks")
	}
	removeWorktreeTrigger(dir, &rpt)
	// Orphan and restore notes print even on error: completed work is worth reporting.
	rpt.Merge(res.Report())
	if err != nil {
		return rpt, fmt.Errorf("uninstall git hooks: %w", err)
	}
	return rpt, nil
}

func removeWorktreeTrigger(dir string, rpt *report.Report) {
	err := githook.RemoveConfigHook(dir)
	if errors.Is(err, vcs.ErrNoRepository) {
		return
	}
	if err != nil {
		rpt.Warn("worktree trigger not removed: %v", err)
	}
	// A link left dangling would show as untracked once its exclude line goes.
	removed, pruneErr := agentslink.Prune(context.Background(), dir)
	if pruneErr != nil {
		rpt.Warn("worktree links not removed: %v", pruneErr)
	}
	if removed > 0 {
		rpt.Note("removed %d AGENTS.md links from worktrees", removed)
	}
}
