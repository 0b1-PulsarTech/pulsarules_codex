package agentslink

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/worktrees"
)

type Scope string

const (
	ScopeAll  Scope = "all"
	ScopeHere Scope = "here"
)

type project struct {
	main     string
	scope    Scope
	files    []string
	isListed map[string]bool
}

func Plan(ctx context.Context, dir string, scope Scope) ([]Link, error) {
	base, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve %q: %w", dir, err)
	}
	var trees []worktrees.Tree
	if trees, err = worktrees.List(ctx, base); err != nil {
		return nil, err
	}
	if scope == ScopeHere {
		if trees, err = onlyCurrent(base, trees); err != nil {
			return nil, err
		}
	}
	var found project
	if found, err = readProject(base, trees); err != nil {
		return nil, err
	}
	found.scope = scope
	var links []Link
	for _, tree := range trees {
		links = append(links, found.links(ctx, tree)...)
	}
	return links, nil
}

func onlyCurrent(base string, trees []worktrees.Tree) ([]worktrees.Tree, error) {
	repo, err := vcs.Open(base)
	if err != nil {
		return nil, fmt.Errorf("find the current worktree: %w", err)
	}
	return slices.DeleteFunc(trees, func(tree worktrees.Tree) bool {
		return disk.Resolved(tree.Path) != disk.Resolved(repo.Root())
	}), nil
}

func readProject(base string, trees []worktrees.Tree) (found project, err error) {
	var gitDir string
	if gitDir, err = vcs.CommonDir(base); err != nil {
		return found, fmt.Errorf("find the main checkout: %w", err)
	}
	// A bare repository, a submodule and a separate git dir have no checkout to link from.
	isBare := slices.ContainsFunc(trees, func(tree worktrees.Tree) bool { return tree.IsBare })
	if filepath.Base(gitDir) == ".git" && !isBare {
		found.main = disk.Resolved(filepath.Dir(gitDir))
	}
	if found.files, err = gitexclude.AgentFiles(base); err != nil {
		return found, fmt.Errorf("list the excluded files: %w", err)
	}
	found.isListed = make(map[string]bool, len(found.files))
	for _, rel := range found.files {
		found.isListed[rel] = true
	}
	// The root file is looked at even unlisted, so the reason for leaving it out is said.
	const rootFile = "AGENTS.md"
	if !found.isListed[rootFile] {
		found.files = append(found.files, rootFile)
	}
	return found, nil
}

func (found project) links(ctx context.Context, tree worktrees.Tree) []Link {
	skipped := func(detail string) []Link {
		return []Link{{Path: tree.Path, State: StateSkipped, Detail: detail}}
	}
	if tree.IsBare {
		return skipped("a bare repository has no files")
	}
	root := disk.Resolved(tree.Path)
	// Git names a submodule's main entry by its git dir, which is no checkout either.
	if tree.IsMain || root == found.main {
		return nil
	}
	if _, err := os.Stat(root); err != nil || tree.IsPrunable {
		return skipped("the worktree folder is missing or prunable")
	}
	if found.main == "" {
		return skipped("there is no main checkout to link from")
	}
	var links []Link
	for _, rel := range found.files {
		if link, isShown := found.classify(ctx, root, rel); isShown {
			links = append(links, link)
		}
	}
	return links
}
