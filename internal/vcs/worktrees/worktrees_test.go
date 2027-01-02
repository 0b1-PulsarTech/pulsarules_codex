package worktrees

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestList(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		setup func(t *testing.T, main, other string) (dir string)
		want  func(main, other string) []Tree
	}{
		{
			name:  "only the main checkout",
			setup: func(_ *testing.T, main, _ string) string { return main },
			want: func(main, _ string) []Tree {
				return []Tree{{Path: main, Branch: "main", IsMain: true}}
			},
		},
		{
			name: "a locked worktree with a newline in its path",
			setup: func(t *testing.T, main, other string) string {
				t.Helper()
				vcstest.Git(t, main, "worktree", "add", "-q", "-b", "odd", other+"\nname")
				vcstest.Git(t, main, "worktree", "lock", other+"\nname")
				return main
			},
			want: func(main, other string) []Tree {
				return []Tree{
					{Path: main, Branch: "main", IsMain: true},
					{Path: other + "\nname", Branch: "odd", IsLocked: true},
				}
			},
		},
		{
			name: "a worktree whose folder is gone is prunable",
			setup: func(t *testing.T, main, other string) string {
				t.Helper()
				vcstest.Git(t, main, "worktree", "add", "-q", "-b", "gone", other)
				if err := os.RemoveAll(other); err != nil {
					t.Fatalf("remove: %v", err)
				}
				return main
			},
			want: func(main, other string) []Tree {
				return []Tree{
					{Path: main, Branch: "main", IsMain: true},
					{Path: other, Branch: "gone", IsPrunable: true},
				}
			},
		},
		{
			name: "a bare repository is marked",
			setup: func(t *testing.T, main, other string) string {
				t.Helper()
				vcstest.Git(t, main, "clone", "-q", "--bare", main, other)
				return other
			},
			want: func(_, other string) []Tree {
				return []Tree{{Path: other, IsMain: true, IsBare: true}}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			main, other := filepath.Join(root, "main"), filepath.Join(root, "other")
			if err = os.Mkdir(main, 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			vcstest.Init(t, main)
			vcstest.Git(t, main, "commit", "-q", "--allow-empty", "-m", "base")
			vcstest.Git(t, main, "branch", "-M", "main")

			got, err := List(t.Context(), testCase.setup(t, main, other))
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if want := testCase.want(main, other); !slices.Equal(got, want) {
				t.Fatalf("List = %+v, want %+v", got, want)
			}
		})
	}
}

func TestList_NoRepository(t *testing.T) {
	t.Parallel()

	if got, err := List(t.Context(), t.TempDir()); err == nil {
		t.Fatalf("List = %+v, want an error", got)
	}
}
