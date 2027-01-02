package worktrees

import (
	"context"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type Tree struct {
	Path, Branch                         string
	IsMain, IsLocked, IsBare, IsPrunable bool
}

func List(ctx context.Context, dir string) ([]Tree, error) {
	out, err := vcs.RunGit(ctx, 0, dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, fmt.Errorf("list worktrees: %w", err)
	}
	var trees []Tree
	tree := Tree{}
	// A blank field closes each record; the last one has lost its own to the trimmed output.
	for field := range strings.SplitSeq(out+"\x00", "\x00") {
		key, value, _ := strings.Cut(field, " ")
		switch key {
		case "worktree":
			tree.Path = value
		case "branch":
			tree.Branch = strings.TrimPrefix(value, "refs/heads/")
		case "locked":
			tree.IsLocked = true
		case "bare":
			tree.IsBare = true
		case "prunable":
			tree.IsPrunable = true
		case "":
			if tree.Path != "" {
				tree.IsMain = len(trees) == 0
				trees = append(trees, tree)
			}
			tree = Tree{}
		}
	}
	return trees, nil
}
