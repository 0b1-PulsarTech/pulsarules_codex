package mcp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

type Use struct {
	Skill  string
	Server string
}

func Uses(skillsDir string, ids []string) []Use {
	var uses []Use
	for _, id := range ids {
		// A skill that is not on disk or not readable cannot be checked, and this is advisory.
		path := filepath.Join(skillsDir, id, "SKILL.md")
		raw, err := os.ReadFile(path) //nolint:gosec // a path under the install dir.
		if err != nil {
			continue
		}
		servers := serversIn(string(raw))
		// The generated navigation skills name their tools without the server prefix.
		if server := unprefixedServer(id); server != "" && !slices.Contains(servers, server) {
			servers = slices.Sorted(slices.Values(append(servers, server)))
		}
		for _, server := range servers {
			uses = append(uses, Use{Skill: id, Server: server})
		}
	}
	return uses
}

func unprefixedServer(id string) string {
	switch id {
	case "gopls-navigation":
		return GoplsBinary
	case "agent-lsp-navigation":
		return mcpserver.AgentLSP
	}
	return ""
}

func serversIn(body string) []string {
	const toolPrefix = "mcp__"
	var servers []string
	rest := body
	for {
		_, after, found := strings.Cut(rest, toolPrefix)
		if !found {
			break
		}
		rest = after
		name, _, closed := strings.Cut(after, "__")
		if closed && isServerName(name) && !slices.Contains(servers, name) {
			servers = append(servers, name)
		}
	}
	slices.Sort(servers)
	return servers
}

func isServerName(name string) bool {
	if name == "" {
		return false
	}
	return !strings.ContainsFunc(name, func(char rune) bool {
		isAlnum := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9'
		return !isAlnum && char != '-'
	})
}
