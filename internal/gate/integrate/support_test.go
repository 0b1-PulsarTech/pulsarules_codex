package integrate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type fixture struct {
	mainDir string
	featDir string
}

func writeFile(tb testing.TB, dir, name, body string) {
	tb.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		tb.Fatalf("write %s: %v", name, err)
	}
}

func commitFile(tb testing.TB, dir, name, body string) {
	tb.Helper()
	writeFile(tb, dir, name, body)
	vcstest.Git(tb, dir, "add", name)
	vcstest.Git(tb, dir, "commit", "-q", "-m", "add "+name)
}

func newFixture(tb testing.TB) fixture {
	tb.Helper()
	root := disktest.PhysicalTempDir(tb)
	mainDir := filepath.Join(root, "main")
	if err := os.Mkdir(mainDir, 0o750); err != nil {
		tb.Fatalf("mkdir: %v", err)
	}
	vcstest.Init(tb, mainDir)
	vcstest.Git(tb, mainDir, "config", "user.name", "Test Author")
	vcstest.Git(tb, mainDir, "config", "user.email", "author@example.test")
	commitFile(tb, mainDir, "base.txt", "base\n")
	featDir := filepath.Join(root, "feat")
	vcstest.Git(tb, mainDir, "worktree", "add", "-q", "-b", "feat", featDir)
	commitFile(tb, featDir, "feat.txt", "feat\n")
	return fixture{mainDir: mainDir, featDir: featDir}
}

func (fix fixture) request() Request {
	return Request{Dir: fix.featDir, Branch: "feat", Target: "main"}
}

func head(tb testing.TB, dir string) string {
	tb.Helper()
	return vcstest.Git(tb, dir, "rev-parse", "HEAD")
}
