package integrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRemovesOwnWorktree(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	req := fix.request()
	req.RemoveWorktree = true

	out, err := Run(t.Context(), req)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, statErr := os.Stat(fix.featDir); !os.IsNotExist(statErr) {
		t.Fatalf("worktree still present: %v", statErr)
	}
	if len(out.Warnings) != 0 {
		t.Fatalf("warnings = %v", out.Warnings)
	}
}

func TestRunKeepsWorktreeByDefault(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	if _, err := Run(t.Context(), fix.request()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, statErr := os.Stat(fix.featDir); statErr != nil {
		t.Fatalf("worktree removed: %v", statErr)
	}
}

func TestRunKeepsWorktreeWithUntrackedFile(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	hook := filepath.Join(fix.mainDir, ".git", "hooks", "post-merge")
	script := "#!/bin/sh\necho out > " + filepath.Join(fix.featDir, "build.out") + "\n"
	//nolint:gosec // A hook must be executable.
	if err := os.WriteFile(hook, []byte(script), 0o700); err != nil {
		t.Fatalf("write hook: %v", err)
	}
	req := fix.request()
	req.RemoveWorktree = true

	out, err := Run(t.Context(), req)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, statErr := os.Stat(fix.featDir); statErr != nil {
		t.Fatalf("worktree with untracked output was removed: %v", statErr)
	}
	if len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], fix.featDir) {
		t.Fatalf("warnings = %v, want one naming %s", out.Warnings, fix.featDir)
	}
}
