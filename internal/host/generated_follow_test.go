package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func skillInstalledIn(skillsDir, id string) bool {
	_, err := os.Stat(filepath.Join(skillsDir, id, "SKILL.md"))
	return err == nil
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestGeneratedSkills_ReinstallPrunesWhatTheWriterNoLongerServes(t *testing.T) {
	testCases := []struct {
		name     string
		first    detect.Set
		second   detect.Set
		settings mcpserver.Settings
		skill    string
	}{
		{"go left the project", detect.NewSet(language.Go), python(), nil, "gopls-navigation"},
		{
			"no language detected",
			detect.NewSet(language.Go),
			detect.NewSet(),
			nil,
			"gopls-navigation",
		},
		{
			"gopls disabled in the project file",
			detect.NewSet(language.Go), detect.NewSet(language.Go),
			mcpserver.Settings{"gopls": {Disabled: true}},
			"gopls-navigation",
		},
		{
			"dart left the project",
			detect.NewSet(
				language.Dart,
			),
			detect.NewSet(language.TypeScript),
			nil,
			"dart-navigation",
		},
	}
	for _, testCase := range testCases {
		//nolint:paralleltest // shares the process PATH.
		t.Run(testCase.name, func(t *testing.T) {
			fakeToolsOnPath(t, "gopls", "dart", "agent-lsp", "ty", "tsgo")
			base := t.TempDir()
			skillsDir := filepath.Join(base, ".claude", "skills")
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.NoMCP = false
			ctx.Languages = testCase.first
			if _, err := (claudeTarget{}).Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			if !skillInstalledIn(skillsDir, testCase.skill) {
				t.Fatalf("%s not installed on the first run", testCase.skill)
			}
			ctx.Languages = testCase.second
			ctx.MCPSettings = testCase.settings
			report, err := (claudeTarget{}).Install(ctx)
			if err != nil {
				t.Fatalf("re-Install: %v", err)
			}
			if skillInstalledIn(skillsDir, testCase.skill) {
				t.Errorf("%s still installed after the server stopped being wired", testCase.skill)
			}
			if joined := strings.Join(
				report.Warnings,
				"\n",
			); strings.Contains(
				joined,
				"skill "+testCase.skill,
			) {
				t.Errorf("warnings = %q", report.Warnings)
			}
		})
	}
}
