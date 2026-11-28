package tracker

import (
	"encoding/json"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

type serverSet struct {
	Servers map[string]json.RawMessage `json:"mcpServers"`
}

type config struct {
	serverSet
	Projects map[string]serverSet `json:"projects"`
}

func Configured(paths []string, projectDir, server string) bool {
	if server == "" {
		server = trackername.DefaultServer
	}
	for _, path := range paths {
		if hasServer(path, projectDir, server) {
			return true
		}
	}
	return false
}

func hasServer(path, projectDir, server string) bool {
	// A missing or malformed file means "not configured": the hook must never block on it.
	raw, err := os.ReadFile(path) //nolint:gosec // the path comes from the host's own hook script.
	if err != nil {
		return false
	}
	var cfg config
	if json.Unmarshal(raw, &cfg) != nil {
		return false
	}
	if _, ok := cfg.Servers[server]; ok {
		return true
	}
	_, ok := cfg.Projects[projectDir].Servers[server]
	return ok
}

func IsWrite(toolName string) bool {
	return strings.HasSuffix(toolName, "update_issue") || strings.HasSuffix(toolName, "add_comment")
}

func IsCommit(command string) bool {
	// simplification: splits on separators and whitespace only, so quoting can mis-split.
	// Upgrade path: tokenize with a shell-aware splitter.
	separators := strings.NewReplacer("&&", ";", "||", ";", "|", ";", "\n", ";")
	segments := strings.Split(separators.Replace(command), ";")
	return slices.ContainsFunc(segments, func(segment string) bool {
		return gitSubcommand(strings.Fields(segment)) == "commit"
	})
}

func gitSubcommand(tokens []string) string {
	if len(tokens) == 0 || path.Base(tokens[0]) != "git" {
		return ""
	}
	valued := []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace"}
	rest := tokens[1:]
	for idx := 0; idx < len(rest); idx++ {
		token := rest[idx]
		switch {
		case slices.Contains(valued, token):
			idx++
		case strings.HasPrefix(token, "-"):
		default:
			return token
		}
	}
	return ""
}
