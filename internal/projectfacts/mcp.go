package projectfacts

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

type Server struct {
	Name    string
	Command string
}

type Servers struct{ byName map[string]Server }

func (servers Servers) Has(name string) bool {
	// "Is it configured"; Codex ClashFound ("can this table be appended") stays in the installer.
	_, ok := servers.byName[name]
	return ok
}

func (servers Servers) Names() []string { return slices.Sorted(maps.Keys(servers.byName)) }

func (servers Servers) Get(name string) (Server, bool) {
	srv, ok := servers.byName[name]
	return srv, ok
}

func (servers Servers) ForCommand(command string) (name string, ok bool) {
	for _, candidate := range servers.Names() {
		if cmd := servers.byName[candidate].Command; cmd != "" && filepath.Base(cmd) == command {
			return candidate, true
		}
	}
	return "", false
}

func (servers Servers) add(name, command string) {
	if current, seen := servers.byName[name]; seen && current.Command != "" {
		return
	}
	servers.byName[name] = Server{Name: name, Command: command}
}

type jsonServers map[string]json.RawMessage

type jsonDoc struct {
	Servers  json.RawMessage            `json:"mcpServers"`
	Projects map[string]json.RawMessage `json:"projects"`
}

func (res *Resolver) buildServers() Servers {
	servers := Servers{byName: map[string]Server{}}
	for _, file := range res.in.MCPFiles {
		res.addJSON(servers, file)
	}
	for _, dir := range res.in.CodexDirs {
		addTOML(servers, filepath.Join(dir, "config.toml"))
	}
	return servers
}

func (res *Resolver) addJSON(servers Servers, file string) {
	// A missing or malformed file means "not configured": every reader is advisory.
	raw, err := os.ReadFile(file) //nolint:gosec // the caller names the host's own config file.
	if err != nil {
		return
	}
	var doc jsonDoc
	if json.Unmarshal(raw, &doc) != nil {
		return
	}
	// Claude Code keys local scope by the real cwd, which differs when a parent is a symlink.
	realDir, err := filepath.EvalSymlinks(res.in.Root)
	if err != nil {
		realDir = res.in.Root
	}
	// Local scope wins over the top level, as it does in Claude Code.
	for _, scope := range []json.RawMessage{
		scopedServers(doc.Projects[res.in.Root]),
		scopedServers(doc.Projects[realDir]),
		doc.Servers,
	} {
		addScope(servers, scope)
	}
}

func scopedServers(entry json.RawMessage) json.RawMessage {
	var scope jsonDoc
	if json.Unmarshal(entry, &scope) != nil {
		return nil
	}
	return scope.Servers
}

func addScope(servers Servers, scope json.RawMessage) {
	var entries jsonServers
	if json.Unmarshal(scope, &entries) != nil {
		return
	}
	for name, entry := range entries {
		var body struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal(entry, &body)
		servers.add(name, body.Command)
	}
}
