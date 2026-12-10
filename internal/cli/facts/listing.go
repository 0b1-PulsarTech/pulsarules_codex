package facts

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/cursor"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/opencode"
)

type listingDir struct {
	dir, glob string
	skills    bool
}

type listingSize struct {
	entries, bytes, hidden int
}

func listingDirs() []listingDir {
	return []listingDir{
		{filepath.Join(claude.RootDir, claude.SkillsSubdir), "*/SKILL.md", true},
		{filepath.Join(claude.RootDir, "agents"), "*.md", false},
		{codex.SkillsDir, "*/SKILL.md", false},
		{opencode.SkillsSubdir, "*/SKILL.md", true},
		{filepath.Join(".opencode", "agents"), "*.md", false},
		{filepath.Join(".cursor", "agents"), "*.md", false},
		{cursor.RulesDir, "*.mdc", false},
	}
}

func writeListing(out io.Writer, root string) error {
	var text strings.Builder
	total := 0
	for _, entry := range listingDirs() {
		files, _ := filepath.Glob(filepath.Join(root, entry.dir, entry.glob))
		if len(files) == 0 {
			continue
		}
		size := measureListing(files, entry.skills)
		total += size.bytes
		fmt.Fprintf(&text, "listing: %s %d entries %d bytes", entry.dir, size.entries, size.bytes)
		if size.hidden > 0 {
			fmt.Fprintf(&text, " (%d hidden)", size.hidden)
		}
		text.WriteString("\n")
	}
	if text.Len() > 0 {
		fmt.Fprintf(&text, "project-listing: %d bytes\n", total)
	}
	if _, err := io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write listing: %w", err)
	}
	return nil
}

func measureListing(files []string, honorsHidden bool) listingSize {
	var size listingSize
	for _, file := range files {
		name, description, hidden := frontmatter(file)
		if hidden && honorsHidden {
			size.hidden++
			continue
		}
		size.entries++
		size.bytes += len(name) + len(description)
	}
	return size
}

func frontmatter(path string) (name, description string, hidden bool) {
	name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if name == "SKILL" {
		name = filepath.Base(filepath.Dir(path))
	}
	//nolint:gosec // G304: path comes from a glob under the analyzed project root.
	raw, err := os.ReadFile(path)
	if err != nil {
		return name, "", false
	}
	lines := strings.Split(string(raw), "\n")
	if lines[0] != "---" {
		return name, "", false
	}
	for _, line := range lines[1:] {
		if line == "---" {
			break
		}
		key, value, _ := strings.Cut(line, ": ")
		switch key {
		case "name":
			name = value
		case "description":
			description = value
		case "disable-model-invocation":
			hidden = value == "true"
		}
	}
	return name, description, hidden
}
