package hook

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func staleMainCheckout(t *testing.T) (mainDir, agentDir string) {
	t.Helper()

	base := t.TempDir()
	mainDir = filepath.Join(base, "main")
	agentDir = filepath.Join(base, "agent")
	gitOrFatal(t, base, "init", "-q", "-b", "main", mainDir)
	writeHookFile(t, mainDir, "clean.go", "package demo\n")
	gitOrFatal(t, mainDir, "add", "-A")
	gitOrFatal(t, mainDir, "commit", "-q", "-m", "first")
	gitOrFatal(t, mainDir, "branch", "old")
	writeHookFile(t, mainDir, "o.go", "package demo\n\n// a "+dash+" b\n")
	gitOrFatal(t, mainDir, "add", "-A")
	gitOrFatal(t, mainDir, "commit", "-q", "-m", "history")
	gitOrFatal(t, mainDir, "checkout", "-q", "old")
	gitOrFatal(t, mainDir, "worktree", "add", "-q", "-b", "agent", agentDir, "main")
	return mainDir, agentDir
}

func TestGovernor_Subagent_StaleMainCheckout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		file       string
		body       string
		wantErrors int
	}{
		{name: "a clean commit is silent", file: "mine.go", body: "package demo\n"},
		{
			name: "the agent's own finding is seen", file: "mine.go",
			body: "package demo\n\n// c " + dash + " d\n", wantErrors: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mainDir, agentDir := staleMainCheckout(t)
			writeHookFile(t, agentDir, testCase.file, testCase.body)
			gitOrFatal(t, agentDir, "add", "-A")
			gitOrFatal(t, agentDir, "commit", "-q", "-m", "agent work")

			got := governor{loader: testLoader()}.subagent(agentDir, mainDir, testEmojiCatalog(t))

			if got.Errors != testCase.wantErrors {
				t.Errorf("Findings = %+v, want %d errors", got, testCase.wantErrors)
			}
		})
	}
}

func TestGovernor_Subagent_ForeignRepository(t *testing.T) {
	t.Parallel()

	mainDir, _ := linkedWorktree(t)
	foreign := t.TempDir()
	vcstest.Init(t, foreign)
	writeHookFile(t, foreign, "hand.go", "package demo\n\n// a "+dash+" b\n")

	got := governor{loader: testLoader()}.subagent(foreign, mainDir, testEmojiCatalog(t))

	if got.Text != "" || got.Total != 0 {
		t.Errorf("Findings = %+v, want silence: the project tree is clean", got)
	}
}
