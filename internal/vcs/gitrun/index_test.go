package gitrun

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	vcstest.Init(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o600); err != nil {
		t.Fatalf("write a.txt: %v", err)
	}
	vcstest.Git(t, dir, "add", "a.txt")
	vcstest.Git(t, dir, "commit", "-q", "-m", "seed")
	return dir
}

type inherited struct{ value, want string }

func TestInheritedIndex(t *testing.T) {
	testCases := []struct {
		name  string
		index func(t *testing.T, repo string) inherited
	}{
		{
			name: "nothing inherited",
			index: func(t *testing.T, _ string) inherited {
				t.Helper()
				return inherited{}
			},
		},
		{
			name: "temporary index in the git dir is kept",
			index: func(t *testing.T, repo string) inherited {
				t.Helper()
				index := filepath.Join(repo, ".git", "next-index-1.lock")
				return inherited{value: index, want: index}
			},
		},
		{
			name: "relative index is resolved from the worktree root",
			index: func(t *testing.T, repo string) inherited {
				t.Helper()
				return inherited{value: ".git/index", want: filepath.Join(repo, ".git", "index")}
			},
		},
		{
			name: "index the caller placed outside any git dir is kept",
			index: func(t *testing.T, _ string) inherited {
				t.Helper()
				index := filepath.Join(t.TempDir(), "index")
				return inherited{value: index, want: index}
			},
		},
		{
			name: "index of another repository is dropped",
			index: func(t *testing.T, _ string) inherited {
				t.Helper()
				return inherited{value: filepath.Join(newRepo(t), ".git", "index")}
			},
		},
		{
			name: "index of a linked worktree is dropped by the main checkout",
			index: func(t *testing.T, repo string) inherited {
				t.Helper()
				linked := filepath.Join(t.TempDir(), "linked")
				vcstest.Git(t, repo, "worktree", "add", "-q", "-b", "feat/linked", linked)
				return inherited{value: filepath.Join(repo, ".git", "worktrees", "linked", "index")}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repo := newRepo(t)
			given := testCase.index(t, repo)
			t.Setenv(indexVariable, given.value)

			if got := InheritedIndex(repo); got != given.want {
				t.Fatalf("InheritedIndex = %q, want %q", got, given.want)
			}
		})
	}
}
