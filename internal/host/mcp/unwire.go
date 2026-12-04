package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcporigin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func Remove(repoDir string) (changed bool, err error) {
	path := filepath.Join(repoDir, ".mcp.json")
	var doc *jsondoc.Document
	doc, err = jsondoc.LoadForRemoval(path)
	if err != nil {
		return false, err
	}
	if !doc.Exists() {
		return false, nil
	}

	strip := removeManagedServers(repoDir)
	changed, err = jsondoc.StripMap(doc, "mcpServers", strip)
	if err != nil {
		return false, fmt.Errorf("strip mcpServers: %w", err)
	}
	if _, recorded := mcporigin.Read(OriginPath(repoDir)); !changed && !recorded {
		return false, nil
	}
	// The gitignore entry goes whenever mcpServers changed, or a surviving .mcp.json
	// would leave it orphaned. A migration leaves a record with no managed entry to strip.
	if err = settleProject(doc, repoDir); err != nil {
		return false, fmt.Errorf("write mcp config: %w", err)
	}
	if err = releaseIgnore(repoDir); err != nil {
		return false, err
	}
	return changed, nil
}

func releaseIgnore(repoDir string) error {
	if _, err := gitignore.Remove(repoDir, ".mcp.json"); err != nil {
		return fmt.Errorf("remove mcp gitignore entry: %w", err)
	}
	// A stuck exclude file is only a warning, and uninstall reports it when it prunes the block.
	_ = gitexclude.DropPaths(repoDir, ".mcp.json")
	return nil
}

func OriginPath(repoDir string) string {
	return filepath.Join(repoDir, ".claude", mcporigin.OriginFileName)
}

func settleProject(doc *jsondoc.Document, repoDir string) error {
	originPath := OriginPath(repoDir)
	if _, found := mcporigin.Read(originPath); !found {
		return doc.SaveOrRemove()
	}
	return mcporigin.Settle(doc, filepath.Join(repoDir, ".mcp.json"), originPath)
}

func Migrate(repoDir string, names []string) (moved []string, err error) {
	var doc *jsondoc.Document
	doc, err = jsondoc.LoadForRemoval(filepath.Join(repoDir, ".mcp.json"))
	if err != nil || !doc.Exists() {
		return nil, err
	}
	var changed bool
	changed, err = jsondoc.StripMap(
		doc,
		"mcpServers",
		func(servers map[string]json.RawMessage) bool {
			for _, name := range names {
				if raw, present := servers[name]; present && movable(name, raw, repoDir) {
					delete(servers, name)
					moved = append(moved, name)
				}
			}
			return len(moved) > 0
		},
	)
	if err != nil || !changed {
		return nil, err
	}
	slices.Sort(moved)
	return moved, settleMigrated(doc, repoDir)
}

func settleMigrated(doc *jsondoc.Document, repoDir string) error {
	if doc.Len() == 0 {
		return settleEmptied(doc, repoDir)
	}
	path := filepath.Join(repoDir, ".mcp.json")
	if err := doc.Save(); err != nil {
		return fmt.Errorf("save %q: %w", path, err)
	}
	if _, found := mcporigin.Read(OriginPath(repoDir)); found {
		return nil
	}
	// An older install wrote our entries with no record, so the baseline is the file without them.
	state, err := mcporigin.Observe(path)
	if err != nil {
		return fmt.Errorf("observe %q: %w", path, err)
	}
	return recordOrigin(repoDir, state)
}

func settleEmptied(doc *jsondoc.Document, repoDir string) error {
	if err := settleProject(doc, repoDir); err != nil {
		return fmt.Errorf("write mcp config: %w", err)
	}
	return releaseIgnore(repoDir)
}

func removeManagedServers(repoDir string) func(map[string]json.RawMessage) bool {
	return func(servers map[string]json.RawMessage) bool {
		changed := false
		// Uninstall cannot know the detected languages, so every managed server is removed,
		// but only an entry that is recognisably ours: a user's own server may share the name.
		for _, name := range mcpserver.ManagedNames() {
			if raw, present := servers[name]; present && isOurs(name, raw, repoDir) {
				delete(servers, name)
				changed = true
			}
		}
		// The tracker entry is ours by shape, so a renamed one is still found.
		for name, raw := range servers {
			if isOwnShape(raw) {
				delete(servers, name)
				changed = true
			}
		}
		return changed
	}
}

func movable(name string, raw json.RawMessage, repoDir string) bool {
	return isOurs(name, raw, repoDir) || isOwnShape(raw)
}

func isOurs(name string, raw json.RawMessage, repoDir string) bool {
	var entry serverEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return false
	}
	return mcpserver.IsManaged(name, entry.Command) && sameDir(entry.Cwd, repoDir)
}

func sameDir(first, second string) bool {
	if first == "" || second == "" {
		return false
	}
	if filepath.Clean(first) == filepath.Clean(second) {
		return true
	}
	firstInfo, firstErr := os.Stat(first)
	secondInfo, secondErr := os.Stat(second)
	return firstErr == nil && secondErr == nil && os.SameFile(firstInfo, secondInfo)
}
