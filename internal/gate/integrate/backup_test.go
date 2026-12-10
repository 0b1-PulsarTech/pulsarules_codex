package integrate

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestBackupNeverOverwritesAnExistingRef(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	featTip := head(t, fix.featDir)
	mainTip := head(t, fix.mainDir)
	ref := "refs/pulsarules/backup/feat/" + featTip[:12]
	vcstest.Git(t, fix.mainDir, "update-ref", ref, mainTip)

	if _, err := backup(t.Context(), fix.mainDir, "feat"); err == nil {
		t.Fatal("backup: want an error for a ref that points elsewhere")
	}
	if got := vcstest.Git(t, fix.mainDir, "rev-parse", ref); got != mainTip {
		t.Fatalf("ref = %s, want it untouched at %s", got, mainTip)
	}
}

func TestBackupAcceptsTheSameRefAgain(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	first, err := backup(t.Context(), fix.mainDir, "feat")
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	second, err := backup(t.Context(), fix.mainDir, "feat")
	if err != nil || second != first {
		t.Fatalf("second backup = %q, %v; want %q", second, err, first)
	}
}
