package integrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/worktrees"
)

type plan struct {
	branchTree worktrees.Tree
	targetTree worktrees.Tree
	count      int
}

func preflight(ctx context.Context, req Request) (plan, error) {
	for _, name := range []string{req.Branch, req.Target} {
		if _, err := git(ctx, req.Dir, "check-ref-format", "--branch", name); err != nil {
			return plan{}, fmt.Errorf("check branch name %q: %w", name, err)
		}
	}
	current, err := git(ctx, req.Dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return plan{}, fmt.Errorf("read head: %w", err)
	}
	if current == "HEAD" {
		return plan{}, fmt.Errorf("%w in %s", ErrDetached, req.Dir)
	}
	if current != req.Branch {
		return plan{}, fmt.Errorf("%w: on %s, want %s", ErrWrongBranch, current, req.Branch)
	}
	trees, err := listWorktrees(ctx, req.Dir)
	if err != nil {
		return plan{}, err
	}
	found := plan{}
	if found.branchTree, err = ownWorktree(ctx, req, trees); err != nil {
		return plan{}, err
	}
	targets := findBranch(trees, req.Target)
	if len(targets) == 0 {
		return plan{}, fmt.Errorf("%w: %s", ErrNotCheckedOut, req.Target)
	}
	found.targetTree = targets[0]
	for _, tree := range []worktrees.Tree{found.branchTree, found.targetTree} {
		if err = requireIdle(ctx, tree.Path); err != nil {
			return plan{}, err
		}
	}
	found.count, err = countAhead(ctx, req)
	return found, err
}

func ownWorktree(ctx context.Context, req Request, trees []worktrees.Tree) (worktrees.Tree, error) {
	owners := findBranch(trees, req.Branch)
	if len(owners) != 1 {
		return worktrees.Tree{}, fmt.Errorf(
			"%w: %s is in %d",
			ErrBranchWorktrees,
			req.Branch,
			len(owners),
		)
	}
	top, err := git(ctx, req.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return worktrees.Tree{}, fmt.Errorf("read worktree root: %w", err)
	}
	if !samePath(top, owners[0].Path) {
		return worktrees.Tree{}, fmt.Errorf(
			"%w: %s is in %s",
			ErrBranchWorktrees,
			req.Branch,
			owners[0].Path,
		)
	}
	return owners[0], nil
}

func samePath(left, right string) bool {
	leftReal, leftErr := filepath.EvalSymlinks(left)
	rightReal, rightErr := filepath.EvalSymlinks(right)
	return leftErr == nil && rightErr == nil && leftReal == rightReal
}

func requireIdle(ctx context.Context, dir string) error {
	status, err := git(ctx, dir, "status", "--porcelain=v1")
	if err != nil {
		return fmt.Errorf("read status: %w", err)
	}
	if status != "" {
		return fmt.Errorf("%w: %s", ErrDirty, dir)
	}
	for _, name := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD"} {
		marker, pathErr := git(ctx, dir, "rev-parse", "--path-format=absolute", "--git-path", name)
		if pathErr != nil {
			return fmt.Errorf("read git path: %w", pathErr)
		}
		if _, statErr := os.Stat(marker); statErr == nil {
			return fmt.Errorf("%w: %s", ErrInProgress, dir)
		}
	}
	return nil
}

func countAhead(ctx context.Context, req Request) (int, error) {
	out, err := git(
		ctx,
		req.Dir,
		"rev-list",
		"--count",
		"refs/heads/"+req.Target+"..refs/heads/"+req.Branch,
	)
	if err != nil {
		return 0, fmt.Errorf("count commits: %w", err)
	}
	count, err := strconv.Atoi(out)
	if err != nil {
		return 0, fmt.Errorf("parse commit count %q: %w", out, err)
	}
	if count == 0 {
		return 0, fmt.Errorf("%w: %s", ErrNoCommits, req.Branch)
	}
	return count, nil
}
