package integrate

import (
	"context"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/worktrees"
)

func listWorktrees(ctx context.Context, dir string) ([]worktrees.Tree, error) {
	trees, err := worktrees.List(ctx, dir)
	if err != nil {
		return nil, withStderr(err)
	}
	return trees, nil
}

func findBranch(trees []worktrees.Tree, branch string) []worktrees.Tree {
	var found []worktrees.Tree
	for _, tree := range trees {
		if tree.Branch == branch {
			found = append(found, tree)
		}
	}
	return found
}

func removeOwnWorktree(ctx context.Context, plan plan) (warning string) {
	tree := plan.branchTree
	if tree.IsMain || tree.IsLocked || tree.Path == plan.targetTree.Path {
		return "worktree kept: " + tree.Path + " is not provably the branch's own"
	}
	if _, err := git(ctx, plan.targetTree.Path, "worktree", "remove", tree.Path); err != nil {
		return "worktree kept: " + err.Error()
	}
	return ""
}
