package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func navigationInstalled(tb testing.TB, skillsDir string) bool {
	tb.Helper()
	_, err := os.Stat(filepath.Join(skillsDir, "agent-lsp-navigation", "SKILL.md"))
	return err == nil
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestVendoredSkills_FollowTheResolvedBackingServer(t *testing.T) {
	testCases := []struct {
		name      string
		tools     []string
		languages detect.Set
		wantLSP   int
		wantNav   bool
	}{
		{"agent-lsp without a backing server", []string{"agent-lsp"}, python(), 0, false},
		{"agent-lsp with ty", []string{"agent-lsp", "ty"}, python(), 10, true},
		{
			"agent-lsp with tsgo only",
			[]string{"agent-lsp", "tsgo"},
			detect.NewSet(language.TypeScript), 9, true,
		},
		{
			"python without ty, typescript with its server",
			[]string{"agent-lsp", "tsgo"},
			detect.NewSet(language.Python, language.TypeScript), 9, true,
		},
	}
	for _, testCase := range testCases {
		//nolint:paralleltest // shares the process PATH.
		t.Run(testCase.name, func(t *testing.T) {
			fakeToolsOnPath(t, testCase.tools...)
			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.NoMCP = false
			ctx.Languages = testCase.languages
			report, err := (claudeTarget{}).Install(ctx)
			if err != nil {
				t.Fatalf("Install: %v", err)
			}
			skillsDir := filepath.Join(base, ".claude", "skills")
			if got := len(lspSkillDirs(t, skillsDir)); got != testCase.wantLSP {
				t.Errorf("installed %d lsp skills, want %d", got, testCase.wantLSP)
			}
			if got := navigationInstalled(t, skillsDir); got != testCase.wantNav {
				t.Errorf("agent-lsp-navigation installed = %v, want %v", got, testCase.wantNav)
			}
			wantNote := testCase.wantLSP == 9
			notes := strings.Join(report.Notes, "\n")
			const skipped = "do not run reliably: lsp-safe-edit"
			if got := strings.Contains(notes, skipped); got != wantNote {
				t.Errorf("skipped note present = %v, want %v: %q", got, wantNote, report.Notes)
			}
			joined := strings.Join(report.Warnings, "\n")
			if !testCase.wantNav && strings.Contains(joined, "agent-lsp-navigation") {
				t.Errorf("warnings name agent-lsp: %q", report.Warnings)
			}
		})
	}
}

func python() detect.Set {
	return detect.NewSet(language.Python)
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestVendoredSkills_ReinstallPrunesWhenTheBackingServerVanishes(t *testing.T) {
	fakeToolsOnPath(t, "agent-lsp", "ty")
	base := t.TempDir()
	skillsDir := filepath.Join(base, ".claude", "skills")
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.NoMCP = false
	ctx.Languages = python()
	if _, err := (claudeTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if got := len(lspSkillDirs(t, skillsDir)); got != 10 {
		t.Fatalf("installed %d lsp skills, want 10", got)
	}
	if !navigationInstalled(t, skillsDir) {
		t.Fatal("agent-lsp-navigation not installed while ty is served")
	}

	fakeToolsOnPath(t, "agent-lsp")
	if _, err := (claudeTarget{}).Install(ctx); err != nil {
		t.Fatalf("re-Install: %v", err)
	}
	if left := lspSkillDirs(t, skillsDir); len(left) != 0 {
		t.Errorf("lsp dirs left after the backing server vanished = %v", left)
	}
	if navigationInstalled(t, skillsDir) {
		t.Error("agent-lsp-navigation left after the backing server vanished")
	}
}
