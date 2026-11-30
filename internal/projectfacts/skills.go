package projectfacts

import (
	"os"
	"path/filepath"
	"slices"
)

type Skills struct{ dirs []string }

func (skills Skills) Installed(id string) bool {
	if id == "" || !filepath.IsLocal(id) || filepath.Base(id) != id {
		return false
	}
	for _, dir := range skills.dirs {
		if hasSkillFile(dir, id) {
			return true
		}
	}
	return false
}

func (skills Skills) IDs() []string {
	var ids []string
	for _, dir := range skills.dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if hasSkillFile(dir, entry.Name()) {
				ids = append(ids, entry.Name())
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func hasSkillFile(dir, id string) bool {
	stat, err := os.Stat(filepath.Join(dir, id, "SKILL.md"))
	return err == nil && stat.Mode().IsRegular()
}
