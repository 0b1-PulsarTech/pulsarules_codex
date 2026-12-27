package vcs

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func staleCheckouts(t *testing.T) (main, agent *Repository, history string) {
	t.Helper()
	dir := t.TempDir()
	mainDir := filepath.Join(dir, "main")
	vcstest.Git(t, dir, "init", "-q", "-b", "main", mainDir)
	vcstest.Git(t, mainDir, "config", "user.email", "test@example.com")
	vcstest.Git(t, mainDir, "config", "user.name", "Test")
	writeAndCommit(t, mainDir, "first", map[string]string{"acme.txt": "a\n"})
	vcstest.Git(t, mainDir, "branch", "old")
	writeAndCommit(t, mainDir, "history", map[string]string{"past.txt": "p\n"})
	var revErr error
	history, revErr = runGit(mainDir, "rev-parse", "HEAD")
	if revErr != nil {
		t.Fatalf("rev-parse: %v", revErr)
	}
	vcstest.Git(t, mainDir, "checkout", "-q", "old")
	agentDir := filepath.Join(dir, "agent")
	vcstest.Git(t, mainDir, "worktree", "add", "-q", "-b", "agent", agentDir, "main")
	opened := make([]*Repository, 0, 2)
	for _, at := range []string{mainDir, agentDir} {
		repo, openErr := Open(at)
		if openErr != nil {
			t.Fatalf("Open(%s): %v", at, openErr)
		}
		opened = append(opened, repo)
	}
	return opened[0], opened[1], history
}

func TestRepository_NearestBase(t *testing.T) {
	t.Parallel()

	main, agent, history := staleCheckouts(t)
	stale, err := agent.MergeBase(main)
	if err != nil || stale == history {
		t.Fatalf("MergeBase() = %q (%v), want a commit older than %q", stale, err, history)
	}

	got, err := agent.NearestBase(main)

	if err != nil || got != history {
		t.Errorf("NearestBase() = %q (%v), want the default branch tip %q", got, err, history)
	}
}

func TestRepository_NearestBase_NoBase(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if got, baseErr := repo.NearestBase(repo); baseErr == nil {
		t.Errorf("NearestBase() = %q, want an error without a commit", got)
	}
	if got, baseErr := repo.TrunkBase(); !errors.Is(baseErr, ErrNoBase) {
		t.Errorf("TrunkBase() = %+v (%v), want ErrNoBase", got, baseErr)
	}
}

func TestSameRepository(t *testing.T) {
	t.Parallel()

	main, agent, _ := staleCheckouts(t)
	foreign := t.TempDir()
	initRepo(t, foreign)
	testCases := []struct {
		name          string
		first, second string
		want          bool
	}{
		{name: "one checkout", first: main.Root(), second: main.Root(), want: true},
		{name: "a linked worktree", first: agent.Root(), second: main.Root(), want: true},
		{name: "another repository", first: foreign, second: main.Root()},
		{name: "not a repository", first: t.TempDir(), second: main.Root()},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := SameRepository(testCase.first, testCase.second); got != testCase.want {
				t.Errorf("SameRepository() = %v, want %v", got, testCase.want)
			}
		})
	}
}
