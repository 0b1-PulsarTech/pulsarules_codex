package agentslink

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

type fixture struct{ root, main, tree string }

func newFixture(t *testing.T) fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	made := fixture{
		root: root,
		main: filepath.Join(root, "main"),
		tree: filepath.Join(root, "tree"),
	}
	if err = os.Mkdir(made.main, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	vcstest.Init(t, made.main)
	vcstest.Git(t, made.main, "commit", "-q", "--allow-empty", "-m", "base")
	write(t, filepath.Join(made.main, "AGENTS.md"), "the owner's text\n")
	if _, err = gitexclude.Add(
		made.main,
		gitexclude.Plan{Targets: []string{"agents"}},
	); err != nil {
		t.Fatalf("exclude: %v", err)
	}
	vcstest.Git(t, made.main, "worktree", "add", "-q", "-b", "feat", made.tree)
	return made
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func symlink(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatalf("symlink: %v", err)
	}
}
