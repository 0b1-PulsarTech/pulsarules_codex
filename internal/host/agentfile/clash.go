package agentfile

import (
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func clash(dest Dest, own, id string) string {
	// Claude, Cursor, Antigravity and Codex identify an agent by its name field; opencode, by path.
	var nameOf func(content []byte) string
	switch dest.Host {
	case subagent.HostClaude, subagent.HostCursor, subagent.HostAntigravity:
		nameOf = frontmatterName
	case subagent.HostCodex:
		nameOf = tomlName
	default:
		return ""
	}
	entries, _ := os.ReadDir(dest.Dir)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || name == own || filepath.Ext(name) != filepath.Ext(own) {
			continue
		}
		path := filepath.Join(dest.Dir, name)
		if _, ours, err := ownedfile.CheckStamped(path); err != nil || ours {
			continue
		}
		content, err := os.ReadFile(path) //nolint:gosec // path is under the agents dir.
		if err == nil && nameOf(content) == id {
			return name
		}
	}
	return ""
}

func warnOverride(req Request, dest Dest, written []string, rep *report.Report) {
	if dest.Host != subagent.HostClaude || req.Global || req.UserClaudeDir == "" {
		return
	}
	userAgents := Dir(req.UserClaudeDir)
	for _, name := range written {
		path := filepath.Join(userAgents, name)
		if exists, ours, err := ownedfile.CheckStamped(path); err == nil && exists && !ours {
			rep.Warn(
				"the project agent %s overrides your user agent %s: Claude prefers the project one",
				filepath.Join(dest.Dir, name), path,
			)
		}
	}
}
