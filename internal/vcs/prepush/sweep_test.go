package prepush

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestSweepDeadCheckouts(t *testing.T) {
	t.Parallel()

	finished := exec.CommandContext(t.Context(), "true")
	if err := finished.Run(); err != nil {
		t.Fatal(err)
	}
	repo := newFixture(t)
	home, scratch := repo.repo.Root(), t.TempDir()
	add := func(parent string) string {
		dir := filepath.Join(scratch, parent, "tree")
		vcstest.Git(t, home, "worktree", "add", "-q", "--detach", dir, repo.tip)
		return dir
	}
	dead := add(fmt.Sprintf("%s%d-1", checkoutPrefix, finished.Process.Pid))
	live := add(fmt.Sprintf("%s%d-1", checkoutPrefix, os.Getpid()))
	foreign := add("acme-1")
	named := add(fmt.Sprintf("%s%d-fix", checkoutPrefix, finished.Process.Pid))
	missing := add(fmt.Sprintf("%s%d-2", checkoutPrefix, finished.Process.Pid))
	if err := os.RemoveAll(filepath.Dir(missing)); err != nil {
		t.Fatal(err)
	}

	if err := AtCommit(repo.repo, repo.middle, func(Pushed) error { return nil }); err != nil {
		t.Fatal(err)
	}

	listed := vcstest.Git(t, home, "worktree", "list", "--porcelain")
	got := []bool{
		isDir(dead),
		isDir(live),
		isDir(foreign),
		isDir(named),
		strings.Contains(listed, "-2/tree"),
	}
	if want := []bool{false, true, true, true, false}; !slices.Equal(got, want) {
		t.Errorf("dead, live, foreign, named and missing checkouts left = %v, want %v", got, want)
	}
	if count := strings.Count(listed, "worktree "); count != 4 {
		t.Errorf("worktrees = %d, want 4:\n%s", count, listed)
	}
}

func isDir(name string) bool {
	stat, err := os.Stat(name)
	return err == nil && stat.IsDir()
}
