package vcs

import (
	"path/filepath"
	"slices"
	"testing"
)

func linkedCheckout(t *testing.T) (main, linked *Repository) {
	t.Helper()
	dir := t.TempDir()
	mainDir := filepath.Join(dir, "main")
	runGitOrFatal(t, dir, "init", "-q", mainDir)
	runGitOrFatal(t, mainDir, "config", "user.email", "test@example.com")
	runGitOrFatal(t, mainDir, "config", "user.name", "Test")
	writeAndCommit(t, mainDir, "first", map[string]string{
		"acme.txt": "a\nb\nc\n", "gone.txt": "x\n",
	})
	linkedDir := filepath.Join(dir, "linked")
	runGitOrFatal(t, mainDir, "worktree", "add", "-q", "-b", "agent", linkedDir)
	writeAndCommit(t, mainDir, "main moves", map[string]string{"other.txt": "o\n"})
	opened := make([]*Repository, 0, 2)
	for _, at := range []string{mainDir, linkedDir} {
		repo, err := Open(at)
		if err != nil {
			t.Fatalf("Open(%s): %v", at, err)
		}
		opened = append(opened, repo)
	}
	return opened[0], opened[1]
}

func TestRepository_MergeBase(t *testing.T) {
	t.Parallel()

	main, linked := linkedCheckout(t)
	base, err := linked.MergeBase(main)
	if err != nil {
		t.Fatalf("MergeBase: %v", err)
	}
	head, err := runGit(linked.Root(), "rev-parse", "HEAD")
	if err != nil || base != head {
		t.Fatalf("MergeBase() = %q (%v), want the linked HEAD %q", base, err, head)
	}
	self, err := main.MergeBase(main)
	mainHead, _ := runGit(main.Root(), "rev-parse", "HEAD")
	if err != nil || self != mainHead {
		t.Fatalf("self MergeBase() = %q (%v), want %q", self, err, mainHead)
	}
}

func TestRepository_ChangesSince(t *testing.T) {
	t.Parallel()

	main, linked := linkedCheckout(t)
	base, err := linked.MergeBase(main)
	if err != nil {
		t.Fatalf("MergeBase: %v", err)
	}
	writeAndCommit(t, linked.Root(), "agent work", map[string]string{
		"acme.txt": "a\nB\nc\n", "added.go": "package acme\n",
	})
	runGitOrFatal(t, linked.Root(), "rm", "-q", "gone.txt")
	runGitOrFatal(t, linked.Root(), "commit", "-q", "-m", "drop")

	got, err := linked.ChangesSince(base)
	if err != nil {
		t.Fatalf("ChangesSince: %v", err)
	}
	paths := make([]string, 0, len(got))
	letters := map[string]byte{}
	for _, change := range got {
		paths = append(paths, change.Path)
		letters[change.Path] = change.Staging
	}
	slices.Sort(paths)
	if !slices.Equal(paths, []string{"acme.txt", "added.go", "gone.txt"}) {
		t.Fatalf("paths = %v", paths)
	}
	if letters["gone.txt"] != 'D' || letters["added.go"] != 'A' || letters["acme.txt"] != 'M' {
		t.Errorf("letters = %v", letters)
	}
	lines, err := linked.ChangedLinesSince(base)
	if err != nil {
		t.Fatalf("ChangedLinesSince: %v", err)
	}
	if lines.Keeps("acme.txt", 1) || !lines.Keeps("acme.txt", 2) {
		t.Errorf("lines = %v, want only line 2 of acme.txt kept", lines)
	}
}

func TestRepository_ChangesSince_BadBase(t *testing.T) {
	t.Parallel()

	_, linked := linkedCheckout(t)
	if _, err := linked.ChangesSince("no-such-ref"); err == nil {
		t.Fatal("ChangesSince(bad ref) err = nil, want an error")
	}
}
