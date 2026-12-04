package claudelocal

import (
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

type Entry struct {
	Type       string            `json:"type,omitempty"`
	Command    string            `json:"command,omitempty"`
	Args       []string          `json:"args,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	AlwaysLoad bool              `json:"alwaysLoad,omitempty"`
	URL        string            `json:"url,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
}

type Named struct {
	Name  string
	Entry Entry
}

type scalarKey struct {
	kind, command, url string
	alwaysLoad         bool
}

func Tracker(names trackername.Names) Named {
	names = names.Resolved()
	own := mcp.OwnTracker(names)
	return Named{
		Name:  names.Server,
		Entry: Entry{Type: own.Type, URL: own.URL, Headers: own.Headers},
	}
}

func (entry Entry) kind() string { return cmp.Or(entry.Type, "stdio") }

func (entry Entry) key() scalarKey {
	return scalarKey{entry.kind(), entry.Command, entry.URL, entry.AlwaysLoad}
}

func (entry Entry) Same(other Entry) bool {
	return entry.key() == other.key() && slices.Equal(entry.Args, other.Args) &&
		maps.Equal(entry.Env, other.Env) && maps.Equal(entry.Headers, other.Headers)
}

type claudeJSON struct {
	Projects map[string]struct {
		Servers map[string]Entry `json:"mcpServers"`
	} `json:"projects"`
}

func Read(claudeJSONPath, project string) map[string]Entry {
	// Advisory read: a missing or malformed file means no local scope.
	raw, err := os.ReadFile(claudeJSONPath) //nolint:gosec // the user's own claude json, read-only.
	if err != nil {
		return nil
	}
	var doc claudeJSON
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}
	for _, key := range []string{ProjectKey(project), project} {
		if scope, found := doc.Projects[key]; found {
			return scope.Servers
		}
	}
	return nil
}

func ProjectKey(dir string) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		resolved = dir
	}
	// Claude keys local scope by the repository top, not the directory it was started in.
	for current := resolved; ; current = filepath.Dir(current) {
		if _, statErr := os.Stat(filepath.Join(current, ".git")); statErr == nil {
			return current
		}
		if filepath.Dir(current) == current {
			return resolved
		}
	}
}
