package integrate

import (
	"errors"
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRunRebaseLeavesSideBranchAlone(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	vcstest.Git(t, fix.mainDir, "config", "rebase.updateRefs", "true")
	vcstest.Git(t, fix.featDir, "branch", "side")
	sideTip := head(t, fix.featDir)
	commitFile(t, fix.mainDir, "main.txt", "main\n")

	if _, err := Run(t.Context(), fix.request()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := vcstest.Git(t, fix.mainDir, "rev-parse", "refs/heads/side"); got != sideTip {
		t.Fatalf("side = %s, want %s", got, sideTip)
	}
}

func TestRunRefusesWhenRebaseDropsEveryCommit(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	featTip := head(t, fix.featDir)
	commitFile(t, fix.mainDir, "main.txt", "main\n")
	vcstest.Git(t, fix.mainDir, "cherry-pick", featTip)
	mainTip := head(t, fix.mainDir)
	req := fix.request()
	req.RemoveWorktree = true

	out, err := Run(t.Context(), req)
	if !errors.Is(err, ErrNoCommits) {
		t.Fatalf("err = %v (out %+v), want ErrNoCommits", err, out)
	}
	if got := head(t, fix.mainDir); got != mainTip {
		t.Fatalf("target = %s, want %s", got, mainTip)
	}
	if _, statErr := os.Stat(fix.featDir); statErr != nil {
		t.Fatalf("worktree removed: %v", statErr)
	}
}

func TestRunMessageCountsCommitsLeftAfterRebase(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	dropped := head(t, fix.featDir)
	commitFile(t, fix.featDir, "second.txt", "second\n")
	commitFile(t, fix.mainDir, "main.txt", "main\n")
	vcstest.Git(t, fix.mainDir, "cherry-pick", dropped)
	req := fix.request()
	req.Message = "merge {count}"

	out, err := Run(t.Context(), req)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := vcstest.Git(t, fix.mainDir, "log", "-1", "--format=%s"); got != "merge 1" {
		t.Fatalf("subject = %q, want %q (outcome %+v)", got, "merge 1", out)
	}
}
