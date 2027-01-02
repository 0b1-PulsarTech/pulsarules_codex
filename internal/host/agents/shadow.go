package agents

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
)

type Shadow struct {
	Path         string
	IsImportOnly bool
	IsAbove      bool
}

func WarnShadows(dir, userClaudeDir string, rpt *report.Report) {
	shadows, err := Shadows(dir, userClaudeDir)
	if err != nil {
		rpt.Warn("could not look for every CLAUDE.md: %v", err)
	}
	for _, shadow := range shadows {
		if shadow.IsAbove {
			rpt.Warn("%s, above this project, hides its AGENTS.md from Claude Code; "+
				"it may serve other projects too", shadow.Path)
			continue
		}
		if shadow.IsImportOnly {
			rpt.Warn("%s only imports AGENTS.md; delete it: Claude Code reads AGENTS.md alone, "+
				"and in a worktree this file hides the linked one", shadow.Path)
			continue
		}
		rpt.Warn("%s hides AGENTS.md from Claude Code; "+
			"move its text into the project section and delete it", shadow.Path)
	}
}

func Shadows(dir, userClaudeDir string) ([]Shadow, error) {
	folder, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve %q: %w", dir, err)
	}
	// A missing AGENTS.md is the same file as no CLAUDE.md, so its error says nothing here.
	project, _ := os.Stat(filepath.Join(folder, FileName))
	userDir, _ := os.Stat(userClaudeDir)
	// Its CLAUDE.md is the user's own even while CLAUDE_CONFIG_DIR points elsewhere.
	var homeClaude fs.FileInfo
	if home, homeErr := os.UserHomeDir(); homeErr == nil {
		homeClaude, _ = os.Stat(filepath.Join(home, ".claude"))
	}
	linked, _ := linkedClaudeFile(folder)
	var found []Shadow
	var failures []error
	start := folder
	for {
		for _, name := range []string{
			"CLAUDE.md", filepath.Join(".claude", "CLAUDE.md"), "CLAUDE.local.md",
		} {
			path := filepath.Join(folder, name)
			parent, _ := os.Stat(filepath.Dir(path))
			// The file AGENTS.md links to holds the text itself: deleting it would lose the only copy.
			isSource := filepath.Join(
				disk.Resolved(filepath.Dir(path)),
				filepath.Base(path),
			) == linked
			if isSource || os.SameFile(parent, userDir) || os.SameFile(parent, homeClaude) {
				continue
			}
			shadow, isShadow, readErr := shadowAt(path, project)
			if failures = append(failures, readErr); isShadow {
				shadow.IsAbove = folder != start
				found = append(found, shadow)
			}
		}
		if folder == filepath.Dir(folder) {
			return found, errors.Join(failures...)
		}
		folder = filepath.Dir(folder)
	}
}

func linkedClaudeFile(dir string) (target string, isLinked bool) {
	target = landing(filepath.Join(dir, FileName))
	switch filepath.Base(target) {
	case "CLAUDE.md", "CLAUDE.local.md":
		return target, true
	}
	return "", false
}

func warnClaudeLink(rpt *report.Report, target, command string) {
	rpt.Warn("%s links to %s; left it alone: move that file over the link, then run %s again",
		FileName, target, command)
}

func shadowAt(path string, project fs.FileInfo) (shadow Shadow, isShadow bool, err error) {
	var stat fs.FileInfo
	stat, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return shadow, false, nil
	}
	if err != nil {
		return shadow, false, fmt.Errorf("check %q: %w", path, err)
	}
	// Anything but a regular file may never end, as a pipe does.
	if !stat.Mode().IsRegular() {
		return shadow, false, nil
	}
	var content []byte
	content, err = os.ReadFile(path) //nolint:gosec // a fixed name above the project.
	if err != nil {
		return shadow, false, fmt.Errorf("read %q: %w", path, err)
	}
	lines := strings.Fields(string(content))
	isImport := !slices.ContainsFunc(lines, func(line string) bool {
		return !slices.Contains([]string{"@AGENTS.md", "@./AGENTS.md", "@../AGENTS.md"}, line)
	})
	shadow = Shadow{Path: path, IsImportOnly: isImport || os.SameFile(stat, project)}
	return shadow, len(lines) > 0, nil
}
