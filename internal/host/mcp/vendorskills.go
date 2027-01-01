package mcp

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/blackwell-systems/agent-lsp/skills"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

const VendoredPrefix = "lsp-"

type Vendored struct {
	Install []string
	Skipped []string
}

func allowedSkills() []string {
	return []string{
		"lsp-dead-code", "lsp-docs", "lsp-edit-symbol", "lsp-explore", "lsp-impact",
		"lsp-implement", "lsp-rename", "lsp-safe-edit", "lsp-understand", "lsp-verify",
	}
}

func requiredTools() map[string][]string {
	return map[string][]string{
		"lsp-verify":    {"get_diagnostics"},
		"lsp-rename":    {"get_diagnostics"},
		"lsp-safe-edit": {"preview_edit", "get_diagnostics"},
	}
}

func ServedLanguages(languages detect.Set, settings mcpserver.Settings) []language.ID {
	plan := mcpserver.Resolve(languages.Sorted(), settings)
	return plan.ServedLanguages(mcpserver.AgentLSP)
}

func WiredLanguages(languages detect.Set, settings mcpserver.Settings) []language.ID {
	plan := mcpserver.Resolve(languages.Sorted(), settings)
	return plan.WiredLanguages()
}

func PlanVendored(served []language.ID) Vendored {
	var plan Vendored
	if len(served) == 0 {
		return plan
	}
	for _, name := range allowedSkills() {
		if unusable(requiredTools()[name], served) {
			plan.Skipped = append(plan.Skipped, name)
			continue
		}
		plan.Install = append(plan.Install, name)
	}
	return plan
}

func unusable(required []string, served []language.ID) bool {
	if len(required) == 0 {
		return false
	}
	return !slices.ContainsFunc(served, func(id language.ID) bool {
		deny := mcpserver.CapabilityFor(mcpserver.AgentLSP, id).Deny
		return !slices.ContainsFunc(required, func(tool string) bool {
			return slices.Contains(deny, tool)
		})
	})
}

func WriteVendored(
	skillsDir string, names []string, ignore gitignore.Mode,
) (backedUp []string, err error) {
	for _, name := range names {
		err = fs.WalkDir(
			skills.Files,
			name,
			func(file string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil || entry.IsDir() {
					return walkErr
				}
				raw, readErr := fs.ReadFile(skills.Files, file)
				if readErr != nil {
					return fmt.Errorf("read %s: %w", file, readErr)
				}
				dir := filepath.Join(skillsDir, filepath.FromSlash(path.Dir(file)))
				moved, writeErr := docs.Write(dir, path.Base(file), owned(string(raw)), ignore)
				backedUp = append(backedUp, moved...)
				return writeErr
			},
		)
		if err != nil {
			return backedUp, fmt.Errorf("write %s skill: %w", name, err)
		}
	}
	return backedUp, nil
}

func owned(body string) string {
	const ownedLine = "<!-- " + ownedfile.Marker + "; re-run install to update, do not hand-edit. -->"
	rest, isFrontmatter := strings.CutPrefix(body, "---\n")
	if !isFrontmatter {
		return ownedLine + "\n\n" + body
	}
	front, after, closed := strings.Cut(rest, "\n---\n")
	if !closed {
		return ownedLine + "\n\n" + body
	}
	return "---\n" + front + "\n---\n\n" + ownedLine + "\n" + after
}
