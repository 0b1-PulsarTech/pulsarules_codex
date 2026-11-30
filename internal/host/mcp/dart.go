package mcp

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func DartOnPath() bool {
	const dartBinary = "dart"
	_, err := exec.LookPath(dartBinary)
	return err == nil
}

func GenerateDartSkill(
	templates fs.FS, skillsDir string, ignore gitignore.Mode,
) (backedUp []string, err error) {
	// Unlike gopls, the dart server has no instructions command, so the header is the whole skill.
	var header []byte
	header, err = fs.ReadFile(templates, "skills/dart-navigation.header.md")
	if err != nil {
		return nil, fmt.Errorf("read dart-navigation header template: %w", err)
	}
	dir := filepath.Join(skillsDir, "dart-navigation")
	backedUp, err = docs.Write(dir, "SKILL.md", string(header), ignore)
	if err != nil {
		return backedUp, fmt.Errorf("write dart-navigation skill: %w", err)
	}
	return backedUp, nil
}
