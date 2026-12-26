package hook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestGovernor_File_Repository(t *testing.T) {
	t.Parallel()

	const seeded = "package demo\n\n// a " + dash + " b\n"
	testCases := []struct {
		name     string
		place    func(t *testing.T, mainDir, agentDir string) string
		wantText string
	}{
		{
			name: "a file in a nested foreign repository is silent",
			place: func(t *testing.T, mainDir, _ string) string {
				t.Helper()
				foreign := filepath.Join(mainDir, "vendored")
				if err := os.MkdirAll(foreign, disk.ModeDirPrivate); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				vcstest.Init(t, foreign)
				writeHookFile(t, foreign, "dash.go", seeded)
				return filepath.Join(foreign, "dash.go")
			},
		},
		{
			name: "a file in the project is reported",
			place: func(t *testing.T, mainDir, _ string) string {
				t.Helper()
				writeHookFile(t, mainDir, "dash.go", seeded)
				return filepath.Join(mainDir, "dash.go")
			},
			wantText: "dash.go",
		},
		{
			name: "a file in a linked worktree is judged by its own root",
			place: func(t *testing.T, _, agentDir string) string {
				t.Helper()
				writeHookFile(t, agentDir, "dash.go", seeded)
				return filepath.Join(agentDir, "dash.go")
			},
			wantText: "dash.go",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mainDir, agentDir := linkedWorktree(t)
			path := testCase.place(t, mainDir, agentDir)

			got := governor{loader: testLoader()}.file(mainDir, path, testEmojiCatalog(t))

			if testCase.wantText == "" && got.Text != "" {
				t.Fatalf("Findings = %+v, want silence", got)
			}
			if !strings.Contains(got.Text, testCase.wantText) {
				t.Errorf("Findings = %+v, want text containing %q", got, testCase.wantText)
			}
			if strings.Contains(got.Text, "..") {
				t.Errorf("Findings = %+v, want a root-relative path", got)
			}
		})
	}
}
