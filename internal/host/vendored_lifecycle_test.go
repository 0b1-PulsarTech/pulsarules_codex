package host

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/opencode"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func lspSkillDirs(tb testing.TB, skillsDir string) []string {
	tb.Helper()
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "lsp-") {
			names = append(names, entry.Name())
		}
	}
	return names
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestVendoredSkills_UninstallLeavesNoLspDir(t *testing.T) {
	testCases := []struct {
		name      string
		target    Target
		skillsRel string
	}{
		{"claude", claudeTarget{}, filepath.Join(".claude", "skills")},
		{"codex", codexTarget{}, filepath.FromSlash(codex.SkillsDir)},
		{"opencode", opencodeTarget{}, filepath.FromSlash(opencode.SkillsSubdir)},
	}
	for _, testCase := range testCases {
		//nolint:paralleltest // shares the process PATH.
		t.Run(testCase.name, func(t *testing.T) {
			fakeToolsOnPath(t, "agent-lsp", "ty")
			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.NoMCP = false
			ctx.Languages = detect.NewSet(language.Python)
			if _, err := testCase.target.Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			skillsDir := filepath.Join(base, testCase.skillsRel)
			if got := len(lspSkillDirs(t, skillsDir)); got != 10 {
				t.Fatalf("installed %d lsp skills, want 10", got)
			}
			if _, err := testCase.target.Uninstall(UninstallContext{Base: base}); err != nil {
				t.Fatalf("Uninstall: %v", err)
			}
			if left := lspSkillDirs(t, skillsDir); len(left) != 0 {
				t.Errorf("uninstall left %v", left)
			}
		})
	}
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestVendoredSkills_ReinstallPrunesWhatThePlanDropped(t *testing.T) {
	fakeToolsOnPath(t, "agent-lsp", "ty")
	base := t.TempDir()
	skillsDir := filepath.Join(base, ".claude", "skills")
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.NoMCP = false
	ctx.Languages = detect.NewSet(language.Python)
	if _, err := (claudeTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	seedFile(t, filepath.Join(skillsDir, "lsp-mine", "SKILL.md"), "mine, no marker\n")

	ctx.Languages = detect.NewSet(language.Go)
	if _, err := (claudeTarget{}).Install(ctx); err != nil {
		t.Fatalf("re-Install: %v", err)
	}
	if left := lspSkillDirs(t, skillsDir); !slices.Equal(left, []string{"lsp-mine"}) {
		t.Errorf("lsp dirs after a Go-only re-install = %v, want [lsp-mine]", left)
	}
	assertPresent(t, filepath.Join(skillsDir, "lsp-mine", "SKILL.md"))
}
