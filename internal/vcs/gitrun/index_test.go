package gitrun

import (
	"cmp"
	"errors"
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

func addWorktree(t *testing.T, repo string) string {
	t.Helper()
	linked := filepath.Join(t.TempDir(), "linked")
	vcstest.Git(t, repo, "worktree", "add", "-q", "-b", "feat/linked", linked)
	return linked
}

type inherited struct {
	value, root, cwd, want string
	wantErr                error
}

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
			name: "index the caller placed outside any git dir is refused",
			index: func(t *testing.T, _ string) inherited {
				t.Helper()
				return inherited{value: filepath.Join(t.TempDir(), "index"), wantErr: ErrLooseIndex}
			},
		},
		{
			name: "copy of another repository's index is refused",
			index: func(t *testing.T, _ string) inherited {
				t.Helper()
				foreign, err := os.ReadFile(filepath.Join(newRepo(t), ".git", "index"))
				if err != nil {
					t.Fatalf("read index: %v", err)
				}
				copied := filepath.Join(t.TempDir(), "index")
				if err = os.WriteFile(copied, foreign, 0o600); err != nil {
					t.Fatalf("write index: %v", err)
				}
				return inherited{value: copied, wantErr: ErrLooseIndex}
			},
		},
		{
			name: "link to another repository's index is refused",
			index: func(t *testing.T, _ string) inherited {
				t.Helper()
				link := filepath.Join(t.TempDir(), "index")
				if err := os.Symlink(filepath.Join(newRepo(t), ".git", "index"), link); err != nil {
					t.Fatalf("link index: %v", err)
				}
				return inherited{value: link, wantErr: ErrLooseIndex}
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
				addWorktree(t, repo)
				return inherited{value: filepath.Join(repo, ".git", "worktrees", "linked", "index")}
			},
		},
		{
			name: "relative index of the hook's repository is dropped by a linked worktree",
			index: func(t *testing.T, repo string) inherited {
				t.Helper()
				return inherited{value: ".git/index", root: addWorktree(t, repo)}
			},
		},
		{
			name: "relative index behind a gitfile is dropped",
			index: func(t *testing.T, repo string) inherited {
				t.Helper()
				linked := addWorktree(t, repo)
				return inherited{value: ".git/index", root: linked, cwd: linked}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repo := newRepo(t)
			given := testCase.index(t, repo)
			t.Setenv(indexVariable, given.value)
			t.Chdir(cmp.Or(given.cwd, repo))

			got, err := InheritedIndex(cmp.Or(given.root, repo))
			if got != given.want || !errors.Is(err, given.wantErr) {
				t.Fatalf("got %q, %v; want %q, %v", got, err, given.want, given.wantErr)
			}
		})
	}
}
