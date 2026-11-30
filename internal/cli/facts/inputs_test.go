package facts

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/opencode"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func TestEnvFor_CopiesTheEnvironment(t *testing.T) {
	t.Parallel()

	got := envFor(flags.Environment{
		Home: "/h", ConfigDir: "/c", CodexHome: "/x", SkillsDir: "/s",
	})
	if got.OpenRepo == nil {
		t.Error("envFor() has no repository opener")
	}
	got.OpenRepo = nil
	want := projectfacts.Env{Home: "/h", ClaudeConfigDir: "/c", CodexHome: "/x", SkillsDir: "/s"}
	if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
		t.Errorf("envFor() = %+v, want %+v", got, want)
	}
}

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
