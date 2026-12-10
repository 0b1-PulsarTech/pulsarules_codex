package integrate

import (
	"context"
	"fmt"
	"strings"
)

type worktree struct {
	path     string
	branch   string
	isMain   bool
	isLocked bool
}

func listWorktrees(ctx context.Context, dir string) ([]worktree, error) {
	out, err := git(ctx, dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, fmt.Errorf("list worktrees: %w", err)
	}
	var trees []worktree
	tree := worktree{}
	for field := range strings.SplitSeq(out, "\x00") {
		key, value, _ := strings.Cut(field, " ")
		switch key {
		case "worktree":
			tree.path = value
		case "branch":
			tree.branch = strings.TrimPrefix(value, "refs/heads/")
		case "locked":
			tree.isLocked = true
		case "":
			if tree.path != "" {
				tree.isMain = len(trees) == 0
				trees = append(trees, tree)
			}
			tree = worktree{}
		}
	}
	if tree.path != "" {
		tree.isMain = len(trees) == 0
		trees = append(trees, tree)
	}
	return trees, nil
}

func findBranch(trees []worktree, branch string) []worktree {
	var found []worktree
	for _, tree := range trees {
		if tree.branch == branch {
			found = append(found, tree)
		}
	}
	return found
}

func removeOwnWorktree(ctx context.Context, plan plan) (warning string) {
	tree := plan.branchTree
	if tree.isMain || tree.isLocked || tree.path == plan.targetTree.path {
		return "worktree kept: " + tree.path + " is not provably the branch's own"
	}
	if _, err := git(ctx, plan.targetTree.path, "worktree", "remove", tree.path); err != nil {
		return "worktree kept: " + err.Error()
	}
	return ""
}
