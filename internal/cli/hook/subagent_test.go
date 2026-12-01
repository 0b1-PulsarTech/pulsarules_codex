package hook

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const dash = "\xe2\x80\x94"

func gitOrFatal(t *testing.T, dir string, args ...string) {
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

func linkedWorktree(t *testing.T) (mainDir, agentDir string) {
	t.Helper()

	base := t.TempDir()
	mainDir = filepath.Join(base, "main")
	agentDir = filepath.Join(base, "agent")
	gitOrFatal(t, base, "init", "-q", "-b", "main", mainDir)
	writeHookFile(t, mainDir, "clean.go", "package demo\n")
	gitOrFatal(t, mainDir, "add", "-A")
	gitOrFatal(t, mainDir, "commit", "-q", "-m", "first")
	gitOrFatal(t, mainDir, "worktree", "add", "-q", "-b", "agent", agentDir)
	return mainDir, agentDir
}

func TestGovernor_Subagent(t *testing.T) {
	t.Parallel()

	const seeded = "package demo\n\n// a " + dash + " b\n"
	testCases := []struct {
		name       string
		commit     bool
		dirty      bool
		wantErrors int
		wantHit    bool
	}{
		{name: "a clean worktree is silent"},
		{name: "a committed finding is still seen", commit: true, wantErrors: 1, wantHit: true},
		{name: "an uncommitted finding is seen", dirty: true, wantErrors: 1, wantHit: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mainDir, agentDir := linkedWorktree(t)
			if testCase.commit {
				writeHookFile(t, agentDir, "hand.go", seeded)
				gitOrFatal(t, agentDir, "add", "-A")
				gitOrFatal(t, agentDir, "commit", "-q", "-m", "agent work")
			}
			if testCase.dirty {
				writeHookFile(t, agentDir, "hand.go", seeded)
			}

			got := governor{loader: testLoader()}.subagent(agentDir, mainDir, testEmojiCatalog(t))

			hit := strings.Contains(got.Text, "hand.go")
			if got.Errors != testCase.wantErrors || hit != testCase.wantHit {
				t.Errorf("Findings = %+v, want errors %d and hit %v",
					got, testCase.wantErrors, testCase.wantHit)
			}
		})
	}
}

func TestGovernor_Subagent_OnlyChangedLines(t *testing.T) {
	t.Parallel()

	mainDir, agentDir := linkedWorktree(t)
	writeHookFile(t, mainDir, "old.go", "package demo\n\n// old "+dash+" marker\n")
	gitOrFatal(t, mainDir, "add", "-A")
	gitOrFatal(t, mainDir, "commit", "-q", "-m", "old")
	gitOrFatal(t, agentDir, "merge", "-q", "main")
	writeHookFile(t, agentDir, "old.go",
		"package demo\n\n// old "+dash+" marker\n\nfunc Fresh() int { return 1 }\n")

	got := governor{loader: testLoader()}.subagent(agentDir, mainDir, testEmojiCatalog(t))

	if got.Total != 0 {
		t.Errorf("Findings = %+v, want the untouched old line ignored", got)
	}
}

func TestGovernor_Subagent_Fallbacks(t *testing.T) {
	t.Parallel()

	mainDir, _ := linkedWorktree(t)
	writeHookFile(t, mainDir, "hand.go", "package demo\n\n// a "+dash+" b\n")
	testCases := []struct {
		name string
		dir  string
		want int
	}{
		{name: "an unreadable cwd falls back to the project", dir: t.TempDir(), want: 1},
		{name: "same checkout reads the dirty tree", dir: mainDir, want: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			gov := governor{loader: testLoader()}
			got := gov.subagent(testCase.dir, mainDir, testEmojiCatalog(t))

			if got.Errors != testCase.want {
				t.Errorf("Findings = %+v, want %d error", got, testCase.want)
			}
		})
	}
}

func TestGovernor_Subagent_NoRepository(t *testing.T) {
	t.Parallel()

	got := governor{loader: testLoader()}.subagent(t.TempDir(), t.TempDir(), testEmojiCatalog(t))

	if got.Text != "" || got.Total != 0 {
		t.Errorf("Findings = %+v, want silence outside a repository", got)
	}
}
