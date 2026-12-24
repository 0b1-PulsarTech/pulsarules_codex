package gitrun

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type separate struct{ base, store, tree string }

func newSeparate(t *testing.T) separate {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve temp dir: %v", err)
	}
	layout := separate{
		base: base, store: filepath.Join(base, "store"), tree: filepath.Join(base, "tree"),
	}
	makeDir(t, filepath.Join(layout.tree, "pkg"))
	if err = os.Rename(filepath.Join(newRepo(t), ".git"), layout.store); err != nil {
		t.Fatalf("move the git dir: %v", err)
	}
	return layout
}

func makeDir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("make %s: %v", dir, err)
	}
	return dir
}

func symlink(t *testing.T, target, link string) string {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("link %s: %v", link, err)
	}
	return link
}

type selected struct {
	gitDir, workTree, dir, cwd string
	isKept                     bool
}

func (layout separate) kept(dir string) selected {
	return selected{gitDir: layout.store, workTree: layout.tree, dir: dir, isKept: true}
}

func (layout separate) dropped(dir string) selected {
	return selected{gitDir: layout.store, workTree: layout.tree, dir: dir}
}

func TestInheritedRepository(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, layout separate) selected
	}{
		{name: "work tree root is kept", given: func(_ *testing.T, layout separate) selected {
			return layout.kept(layout.tree)
		}},
		{name: "directory below the work tree is kept", given: func(
			_ *testing.T, layout separate,
		) selected {
			return layout.kept(filepath.Join(layout.tree, "pkg"))
		}},
		{name: "paths relative to the hook directory are resolved", given: func(
			_ *testing.T, layout separate,
		) selected {
			return selected{
				gitDir: "../store", workTree: ".", dir: "pkg", cwd: layout.tree, isKept: true,
			}
		}},
		{name: "relative work tree git left as typed is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			return selected{
				gitDir: layout.store, workTree: "..", dir: layout.tree, cwd: layout.tree,
			}
		}},
		{name: "link to the work tree is kept", given: func(
			t *testing.T, layout separate,
		) selected {
			t.Helper()
			return layout.kept(symlink(t, layout.tree, filepath.Join(layout.base, "link")))
		}},
		{name: "git dir alone is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			return selected{gitDir: layout.store, dir: layout.tree}
		}},
		{name: "work tree alone is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			return selected{workTree: layout.tree, dir: layout.tree}
		}},
		{name: "git dir without a HEAD is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			return selected{gitDir: layout.tree, workTree: layout.tree, dir: layout.tree}
		}},
		{name: "work tree that is a file is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			head := filepath.Join(layout.store, "HEAD")
			return selected{gitDir: layout.store, workTree: head, dir: head}
		}},
		{name: "directory outside the work tree is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			return layout.dropped(layout.base)
		}},
		{name: "link leaving the work tree is dropped", given: func(
			t *testing.T, layout separate,
		) selected {
			t.Helper()
			return layout.dropped(symlink(t, layout.base, filepath.Join(layout.tree, "out")))
		}},
		{name: "missing directory is dropped", given: func(
			_ *testing.T, layout separate,
		) selected {
			return layout.dropped(filepath.Join(layout.tree, "gone"))
		}},
		{name: "work tree with its own repository is dropped", given: func(
			t *testing.T, layout separate,
		) selected {
			t.Helper()
			vcstest.Init(t, layout.tree)
			return layout.dropped(layout.tree)
		}},
		{name: "directory below a nested checkout is dropped", given: func(
			t *testing.T, layout separate,
		) selected {
			t.Helper()
			nested := makeDir(t, filepath.Join(layout.tree, "sub", "pkg"))
			gitFile := filepath.Join(layout.tree, "sub", ".git")
			if err := os.WriteFile(gitFile, []byte("gitdir: elsewhere\n"), 0o600); err != nil {
				t.Fatalf("write %s: %v", gitFile, err)
			}
			return layout.dropped(nested)
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			layout := newSeparate(t)
			given := testCase.given(t, layout)
			t.Setenv(gitDirVariable, given.gitDir)
			t.Setenv(workTreeVariable, given.workTree)
			t.Chdir(cmp.Or(given.cwd, layout.base))

			var want []string
			if given.isKept {
				want = []string{
					gitDirVariable + "=" + layout.store, workTreeVariable + "=" + layout.tree,
				}
			}
			if got := inheritedRepository(given.dir); !slices.Equal(got, want) {
				t.Fatalf("inheritedRepository(%q) = %q, want %q", given.dir, got, want)
			}
		})
	}
}

func TestCall_Run_SeparateGitDir(t *testing.T) {
	layout := newSeparate(t)
	t.Setenv(gitDirVariable, layout.store)
	t.Setenv(workTreeVariable, layout.tree)

	call := Call{Dir: layout.tree, Args: []string{"rev-parse", "--absolute-git-dir"}}
	got, err := call.Run(t.Context())
	if err != nil || got != layout.store {
		t.Fatalf("Run = %q, %v; want %q", got, err, layout.store)
	}
}
