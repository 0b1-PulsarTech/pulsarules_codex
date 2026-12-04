package claudelocal

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

type Entry struct {
	Command    string            `json:"command"`
	Args       []string          `json:"args,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	AlwaysLoad bool              `json:"alwaysLoad,omitempty"`
}

func (entry Entry) Same(other Entry) bool {
	return entry.Command == other.Command && entry.AlwaysLoad == other.AlwaysLoad &&
		slices.Equal(entry.Args, other.Args) && maps.Equal(entry.Env, other.Env)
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
