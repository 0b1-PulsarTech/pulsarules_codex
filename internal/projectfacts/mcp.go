package projectfacts

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claudelocal"
)

type Host int

const (
	HostClaude Host = iota + 1
	HostCodex
)

type Server struct {
	Name       string
	Command    string
	Args       []string
	Host       Host
	AlwaysLoad bool
}

type Servers struct{ byHost map[Host]map[string]Server }

func (servers Servers) For(host Host) Servers {
	return Servers{byHost: map[Host]map[string]Server{host: servers.byHost[host]}}
}

func (servers Servers) all() map[string]Server {
	// Claude entries come first, so a name both hosts configure reports the Claude one.
	merged := map[string]Server{}
	for _, host := range []Host{HostClaude, HostCodex} {
		for name, srv := range servers.byHost[host] {
			if current, seen := merged[name]; !seen || current.Command == "" {
				merged[name] = srv
			}
		}
	}
	return merged
}

func (servers Servers) Has(name string) bool {
	// "Is it configured"; Codex ClashFound ("can this table be appended") stays in the installer.
	_, ok := servers.all()[name]
	return ok
}

func (servers Servers) Names() []string { return slices.Sorted(maps.Keys(servers.all())) }

func (servers Servers) Get(name string) (Server, bool) {
	srv, ok := servers.all()[name]
	return srv, ok
}

func (servers Servers) ForCommand(command string) (name string, ok bool) {
	merged := servers.all()
	for _, candidate := range servers.Names() {
		if cmd := merged[candidate].Command; cmd != "" && filepath.Base(cmd) == command {
			return candidate, true
		}
	}
	return "", false
}

func (servers Servers) add(srv Server) {
	if current, seen := servers.byHost[srv.Host][srv.Name]; seen && current.Command != "" {
		return
	}
	if servers.byHost[srv.Host] == nil {
		servers.byHost[srv.Host] = map[string]Server{}
	}
	servers.byHost[srv.Host][srv.Name] = srv
}

type jsonServers map[string]json.RawMessage

type jsonDoc struct {
	Servers  json.RawMessage            `json:"mcpServers"`
	Projects map[string]json.RawMessage `json:"projects"`
}

func (res *Resolver) buildServers() Servers {
	servers := Servers{byHost: map[Host]map[string]Server{}}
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
		scopedServers(doc.Projects[claudelocal.ProjectKey(res.in.Root)]),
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
			Command    string   `json:"command"`
			Args       []string `json:"args"`
			AlwaysLoad bool     `json:"alwaysLoad"`
		}
		_ = json.Unmarshal(entry, &body)
		servers.add(Server{
			Name: name, Command: body.Command, Args: body.Args, Host: HostClaude,
			AlwaysLoad: body.AlwaysLoad,
		})
	}
}
