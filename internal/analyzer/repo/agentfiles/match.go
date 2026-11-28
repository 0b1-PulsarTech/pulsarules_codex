package agentfiles

import (
	"path"
	"slices"
	"strings"
)

func isAgentPath(file string) bool {
	dirs := []string{".claude", ".codex", ".opencode", ".agents", ".cursor"}
	names := []string{"claude.md", "agents.md", ".mcp.json", "opencode.json"}
	file = strings.ToLower(file)
	dir, base := path.Split(file)
	if slices.Contains(dirs, base) || slices.Contains(names, base) {
		return true
	}
	for segment := range strings.SplitSeq(strings.TrimSuffix(dir, "/"), "/") {
		if slices.Contains(dirs, segment) {
			return true
		}
	}
	return false
}
