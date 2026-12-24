package prepush

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

type fixture struct {
	repo                        *vcs.Repository
	published, middle, tip      string
	emptyTree, blob, zero, gone string
}

func commitFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	vcstest.Git(t, dir, "add", name)
	vcstest.Git(t, dir, "commit", "-q", "-m", name)
	return vcstest.Git(t, dir, "rev-parse", "HEAD")
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	dir := t.TempDir()
	vcstest.Init(t, dir)
	published := commitFile(t, dir, "base.txt", "base\n")
	vcstest.Git(t, dir, "update-ref", "refs/remotes/origin/main", published)
	vcstest.Git(t, dir, "switch", "-q", "-c", "feat/acme")
	middle := commitFile(t, dir, "one.txt", "one\n")
	tip := commitFile(t, dir, "two.txt", "two\n")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return fixture{
		repo: repo, published: published, middle: middle, tip: tip,
		emptyTree: vcstest.Git(t, dir, "hash-object", "-t", "tree", os.DevNull),
		blob:      vcstest.Git(t, dir, "rev-parse", "HEAD:base.txt"),
		zero:      "0000000000000000000000000000000000000000",
		gone:      "1111111111111111111111111111111111111111",
	}
}
