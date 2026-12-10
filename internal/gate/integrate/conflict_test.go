package integrate

import (
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRunRebaseConflictAbortsCleanly(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	commitFile(t, fix.mainDir, "clash.txt", "main side\n")
	commitFile(t, fix.featDir, "clash.txt", "feat side\n")
	mainTip := head(t, fix.mainDir)
	featTip := head(t, fix.featDir)

	_, err := Run(t.Context(), fix.request())
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	if got := head(t, fix.mainDir); got != mainTip {
		t.Fatalf("target = %s, want %s", got, mainTip)
	}
	if got := head(t, fix.featDir); got != featTip {
		t.Fatalf("branch = %s, want %s", got, featTip)
	}
	if got := vcstest.Git(t, fix.featDir, "branch", "--show-current"); got != "feat" {
		t.Fatalf("branch worktree on %q, want feat", got)
	}
	for _, dir := range []string{fix.mainDir, fix.featDir} {
		if status := vcstest.Git(t, dir, "status", "--porcelain"); status != "" {
			t.Fatalf("%s dirty: %q", dir, status)
		}
	}
}

func TestRunMergeStrategyConflictAborts(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	commitFile(t, fix.mainDir, "clash.txt", "main side\n")
	commitFile(t, fix.featDir, "clash.txt", "feat side\n")
	mainTip := head(t, fix.mainDir)
	req := fix.request()
	req.Strategy = StrategyMerge

	_, err := Run(t.Context(), req)
	if !errors.Is(err, ErrMergeFailed) {
		t.Fatalf("err = %v, want ErrMergeFailed", err)
	}
	if head(t, fix.mainDir) != mainTip {
		t.Fatalf("target moved")
	}
	if status := vcstest.Git(t, fix.mainDir, "status", "--porcelain"); status != "" {
		t.Fatalf("target dirty after abort: %q", status)
	}
}
