package agentfiles

import "slices"

func agentDirs() []string {
	return []string{".claude", ".codex", ".opencode", ".agents", ".cursor"}
}

func agentFileNames() []string {
	return []string{"claude.md", "agents.md", ".mcp.json", "opencode.json"}
}

func isAgentName(segment string) bool {
	return slices.Contains(agentDirs(), segment) || slices.Contains(agentFileNames(), segment)
}

func installExcludes(name string) bool {
	// The names `pulsarules install` writes to info/exclude; CLAUDE.md is never among them.
	return isAgentName(name) && name != "claude.md"
}
