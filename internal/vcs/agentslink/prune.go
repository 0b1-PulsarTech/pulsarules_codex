package agentslink

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/worktrees"
)

func Prune(ctx context.Context, dir string) (removed int, err error) {
	base, absErr := filepath.Abs(dir)
	if absErr != nil {
		return 0, fmt.Errorf("resolve %q: %w", dir, absErr)
	}
	var trees []worktrees.Tree
	if trees, err = worktrees.List(ctx, base); err != nil {
		return 0, err
	}
	var found project
	if found, err = readProject(base, trees); err != nil || found.main == "" {
		return 0, err
	}
	var failures []error
	for _, tree := range trees {
		if tree.IsMain {
			continue
		}
		for _, rel := range found.files {
			path := filepath.Join(disk.Resolved(tree.Path), filepath.FromSlash(rel))
			// Only a link to the very file we link to is ours, and only once it leads nowhere.
			target, readErr := os.Readlink(path)
			if readErr != nil || target != filepath.Join(found.main, filepath.FromSlash(rel)) ||
				!isBroken(path) {
				continue
			}
			if removeErr := os.Remove(path); removeErr != nil {
				failures = append(failures, fmt.Errorf("remove the link: %w", removeErr))
				continue
			}
			removed++
		}
	}
	return removed, errors.Join(failures...)
}
