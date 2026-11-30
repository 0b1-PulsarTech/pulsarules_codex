package facts

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/opencode"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func TestInputsFor_UsesTheHostLayoutNames(t *testing.T) {
	t.Parallel()

	root, home := t.TempDir(), t.TempDir()
	got := projectfacts.InputsFor(root, projectfacts.Env{Home: home})
	for _, want := range []string{
		filepath.Join(root, claude.RootDir, claude.SkillsSubdir),
		filepath.Join(root, codex.SkillsDir),
		filepath.Join(root, opencode.SkillsSubdir),
		filepath.Join(home, claude.RootDir, claude.SkillsSubdir),
		filepath.Join(home, codex.SkillsDir),
		filepath.Join(home, opencode.SkillsSubdir),
	} {
		if !slices.Contains(got.SkillsDirs, want) {
			t.Errorf("SkillsDirs lacks %q: %v", want, got.SkillsDirs)
		}
	}
	if !slices.Contains(got.CodexDirs, filepath.Join(home, codex.RootDir)) {
		t.Errorf("CodexDirs lacks the user codex dir: %v", got.CodexDirs)
	}
}
