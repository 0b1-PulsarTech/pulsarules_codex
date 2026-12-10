package integrate

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestListWorktreesKeepsNewlinesInPaths(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	odd := filepath.Join(filepath.Dir(fix.featDir), "odd\nname")
	vcstest.Git(t, fix.mainDir, "worktree", "add", "-q", "-b", "odd", odd)

	trees, err := listWorktrees(t.Context(), fix.mainDir)
	if err != nil {
		t.Fatalf("listWorktrees: %v", err)
	}
	found := findBranch(trees, "odd")
	if len(found) != 1 || found[0].path != odd {
		t.Fatalf("odd worktrees = %+v, want one at %q", found, odd)
	}
}
