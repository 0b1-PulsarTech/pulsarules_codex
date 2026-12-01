package hook

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func stopGit(t *testing.T, dir string, args ...string) {
	t.Helper()

	full := append([]string{
		"-C", dir, "-c", "user.email=a@example.test", "-c", "user.name=acme",
		"-c", "core.hooksPath=/dev/null",
	}, args...)
	if out, err := exec.CommandContext(context.Background(), "git", full...).
		CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func touchFile(t *testing.T, dir, name string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func TestDispatchStop_WorkTreeFromCWD(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		cwd     func(mainDir, agentDir, foreignDir string) string
		wantHit string
		wantNot string
	}{
		{
			name:    "a linked worktree is analysed",
			cwd:     func(_, agentDir, _ string) string { return agentDir },
			wantHit: "wt_only.txt", wantNot: "main_only.txt",
		},
		{
			name:    "a foreign repository falls back to the project",
			cwd:     func(_, _, foreignDir string) string { return foreignDir },
			wantHit: "main_only.txt", wantNot: "foreign_only.txt",
		},
		{
			name:    "an empty cwd keeps the project",
			cwd:     func(string, string, string) string { return "" },
			wantHit: "main_only.txt", wantNot: "wt_only.txt",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			mainDir := filepath.Join(base, "main")
			agentDir := filepath.Join(base, "agent")
			foreignDir := filepath.Join(base, "foreign")
			stopGit(t, base, "init", "-q", mainDir)
			touchFile(t, mainDir, "base.txt")
			stopGit(t, mainDir, "add", "-A")
			stopGit(t, mainDir, "commit", "-q", "-m", "first")
			stopGit(t, mainDir, "worktree", "add", "-q", "-b", "agent", agentDir)
			stopGit(t, base, "init", "-q", foreignDir)
			touchFile(t, mainDir, "main_only.txt")
			touchFile(t, agentDir, "wt_only.txt")
			touchFile(t, foreignDir, "foreign_only.txt")
			disp, out := dispatchCapture(Deps{
				ProjectDir: mainDir,
				Governance: stubGovernance("\nblock\n", 1),
			})
			payload := fmt.Appendf(nil, `{"session_id":%q,"cwd":%q}`,
				uniqueSessionID(t), testCase.cwd(mainDir, agentDir, foreignDir))

			_ = disp.Dispatch("stop", payload)
			listing := stopListing(t, out.String())

			if !strings.Contains(listing, testCase.wantHit) ||
				strings.Contains(listing, testCase.wantNot) {
				t.Errorf(
					"listing = %q, want %q and not %q",
					listing,
					testCase.wantHit,
					testCase.wantNot,
				)
			}
		})
	}
}
