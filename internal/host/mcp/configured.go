package mcp

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

type serverNames struct {
	Servers map[string]json.RawMessage `json:"mcpServers"`
}

type userConfig struct {
	serverNames
	Projects map[string]serverNames `json:"projects"`
}

func Configured(projectDir, userFile string) map[string]bool {
	configured := map[string]bool{}
	var project serverNames
	readJSON(filepath.Join(projectDir, ".mcp.json"), &project)
	var user userConfig
	readJSON(userFile, &user)
	// Claude Code keys local scope by the real cwd, which differs when a parent is a symlink.
	realDir, err := filepath.EvalSymlinks(projectDir)
	if err != nil {
		realDir = projectDir
	}
	for _, servers := range []map[string]json.RawMessage{
		project.Servers, user.Servers,
		user.Projects[projectDir].Servers, user.Projects[realDir].Servers,
	} {
		for name := range servers {
			configured[name] = true
		}
	}
	return configured
}

func readJSON(path string, into any) {
	// A missing or malformed file means "not configured"; the check is advisory.
	raw, err := os.ReadFile(path) //nolint:gosec // a fixed config path under the project or home.
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, into)
}

func MissingWarnings(uses []Use, configured map[string]bool) []string {
	firstSkill := map[string]string{}
	for _, use := range uses {
		if _, seen := firstSkill[use.Server]; !seen && !configured[use.Server] {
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
