package host

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func TestClaudeInstall_KeepSkillsLeavesTheSkillTreeAlone(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.KeepSkills = true
	ctx.NoHooks = false
	ctx.SettingsFile = "settings.json"
	if _, err := (claudeTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	disktest.AssertMissing(t, filepath.Join(base, ".claude", "skills", "go-style", "SKILL.md"))
	assertPresent(t, filepath.Join(base, ".claude", "settings.json"))
}

func TestOpencodeInstall_NoRulesSkipsTheAgentsFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		noRules bool
	}{
		{name: "rules on writes AGENTS.md"},
		{name: "rules off leaves it out", noRules: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.NoRules = testCase.noRules
			if _, err := (opencodeTarget{}).Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			path := filepath.Join(base, "AGENTS.md")
			if testCase.noRules {
				disktest.AssertMissing(t, path)
				return
			}
			assertPresent(t, path)
		})
	}
}

func TestInstallSkills_NeutralOnlyPrunesLanguageSkills(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	first := newTestContext(t, base, []string{"go-style", "commits"})
	first.Languages = detect.NewSet(language.Go)
	if _, err := (claudeTarget{}).Install(first); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	goStyle := filepath.Join(base, ".claude", "skills", "go-style", "SKILL.md")
	requirePresent(t, goStyle)

	second := newTestContext(t, base, []string{"commits"})
	second.PruneLanguages, second.NeutralOnly = true, true
	if _, err := (claudeTarget{}).Install(second); err != nil {
		t.Fatalf("second Install: %v", err)
	}
	disktest.AssertMissing(t, goStyle)
	assertPresent(t, filepath.Join(base, ".claude", "skills", "commits", "SKILL.md"))
}
