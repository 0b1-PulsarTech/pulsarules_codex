package integrate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRunRefusesBranchInTwoWorktrees(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	second := filepath.Join(filepath.Dir(fix.featDir), "feat2")
	vcstest.Git(t, fix.mainDir, "worktree", "add", "-q", "--force", second, "feat")
	req := fix.request()
	req.Dir = second
	req.RemoveWorktree = true
	mainTip := head(t, fix.mainDir)

	_, err := Run(t.Context(), req)
	if !errors.Is(err, ErrBranchWorktrees) {
		t.Fatalf("err = %v, want ErrBranchWorktrees", err)
	}
	if !strings.Contains(err.Error(), "feat") {
		t.Fatalf("err = %v, want it to name the branch", err)
	}
	if head(t, fix.mainDir) != mainTip {
		t.Fatalf("target moved on a refusal")
	}
	for _, dir := range []string{fix.featDir, second} {
		if _, statErr := os.Stat(dir); statErr != nil {
			t.Fatalf("worktree removed: %v", statErr)
		}
	}
}

func TestRunNamesTheMissingTarget(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	req := fix.request()
	req.Target = "missing"

	_, err := Run(t.Context(), req)
	if !errors.Is(err, ErrNotCheckedOut) || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("err = %v, want ErrNotCheckedOut naming missing", err)
	}
}

func TestRunIgnoresInheritedRepositoryVariables(t *testing.T) {
	fix := newFixture(t)
	other := t.TempDir()
	vcstest.Init(t, other)
	commitFile(t, other, "other.txt", "other\n")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)

	if _, err := Run(t.Context(), fix.request()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(fix.mainDir, "feat.txt")); statErr != nil {
		t.Fatalf("feature not merged into the target: %v", statErr)
	}
}
