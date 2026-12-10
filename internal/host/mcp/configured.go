package mcp

import (
	"fmt"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

func ConfiguredServers() []string {
	return mcpserver.ManagedNames()
}

func MissingWarnings(uses []Use, configured func(name string) bool) []string {
	firstSkill := map[string]string{}
	for _, use := range uses {
		if _, seen := firstSkill[use.Server]; !seen && !configured(use.Server) {
			firstSkill[use.Server] = use.Skill
		}
	}
	warnings := make([]string, 0, len(firstSkill))
	for _, server := range slices.Sorted(maps.Keys(firstSkill)) {
		warnings = append(warnings, fmt.Sprintf(
			"warning: skill %s uses MCP server %s, which this project does not configure",
			firstSkill[server], server,
		))
	}
	return warnings
}
