package vcs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func linkedCheckout(t *testing.T) (main, linked *Repository) {
	t.Helper()
	dir := t.TempDir()
	mainDir := filepath.Join(dir, "main")
	vcstest.Git(t, dir, "init", "-q", "-b", "main", mainDir)
	vcstest.Git(t, mainDir, "config", "user.email", "test@example.com")
	vcstest.Git(t, mainDir, "config", "user.name", "Test")
	writeAndCommit(t, mainDir, "first", map[string]string{
		"acme.txt": "a\nb\nc\n", "gone.txt": "x\n",
	})
	linkedDir := filepath.Join(dir, "linked")
	vcstest.Git(t, mainDir, "worktree", "add", "-q", "-b", "agent", linkedDir)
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
	vcstest.Git(t, linked.Root(), "rm", "-q", "gone.txt")
	vcstest.Git(t, linked.Root(), "commit", "-q", "-m", "drop")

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

func TestRepository_StatusSince(t *testing.T) {
	t.Parallel()

	main, linked := linkedCheckout(t)
	base, err := linked.MergeBase(main)
	if err != nil {
		t.Fatal(err)
	}
	writeAndCommit(t, linked.Root(), "branch", map[string]string{"added.go": "package acme\n"})
	if err = os.WriteFile(
		filepath.Join(linked.Root(), "acme.txt"),
		[]byte("z\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		name    string
		base    string
		want    []string
		wantErr bool
	}{
		{name: "head keeps the worktree alone", base: "HEAD", want: []string{"acme.txt"}},
		{
			name: "a base adds the commits, each path once", base: base,
			want: []string{"acme.txt", "added.go"},
		},
		{name: "an unknown base", base: "no-such-ref", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			status, statusErr := linked.StatusSince(testCase.base)
			if (statusErr != nil) != testCase.wantErr {
				t.Fatalf("StatusSince() err = %v, wantErr %v", statusErr, testCase.wantErr)
			}
			var got []string
			for _, change := range status.Changes {
				got = append(got, change.Path)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("paths = %v, want %v", got, testCase.want)
			}
		})
	}
}
