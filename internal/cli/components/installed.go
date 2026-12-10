package components

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/antigravity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/opencode"
)

type Dirs struct {
	Base      string
	ClaudeDir string
	Global    bool
}

func InstalledSkills(dirs Dirs, targets []string) []string {
	var ids []string
	for _, dir := range skillDirs(dirs, targets) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if _, statErr := os.Stat(filepath.Join(dir, entry.Name(), "SKILL.md")); statErr == nil {
				ids = append(ids, entry.Name())
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func skillDirs(dirs Dirs, targets []string) []string {
	var found []string
	for _, name := range targets {
		switch name {
		case "claude":
			root := dirs.ClaudeDir
			if root == "" {
				root = filepath.Join(dirs.Base, claude.RootDir)
			}
			found = append(found, filepath.Join(root, claude.SkillsSubdir))
		case "codex", "agents":
			found = append(found, filepath.Join(dirs.Base, codex.SkillsDir))
		case "opencode":
			found = append(found, filepath.Join(dirs.Base, opencode.SkillsSubdir))
		case "antigravity":
			found = append(found, antigravity.Scope{Base: dirs.Base, Global: dirs.Global}.Skills())
		}
	}
	return found
}
