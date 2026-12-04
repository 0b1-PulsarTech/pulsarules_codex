package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

type serverEntry struct {
	Command    string            `json:"command"`
	Args       []string          `json:"args"`
	Cwd        string            `json:"cwd"`
	Env        map[string]string `json:"env,omitempty"`
	AlwaysLoad bool              `json:"alwaysLoad,omitempty"`
}

func Write(
	repoDir string, available []mcpserver.Server, ignore gitignore.Mode,
) (wired, clashed []string, err error) {
	var rendered map[string]json.RawMessage
	rendered, err = renderServers(repoDir, available)
	if err != nil {
		return nil, nil, fmt.Errorf("render servers: %w", err)
	}
	path := filepath.Join(repoDir, ".mcp.json")
	var doc *jsondoc.Document
	doc, err = jsondoc.Load(path)
	if err != nil {
		// With nothing to write there is nothing to prune from a file we cannot read either.
		if len(available) == 0 && errors.Is(err, jsondoc.ErrUnparseable) {
			return nil, nil, nil
		}
		return nil, nil, jsondoc.PrefixParse(err, "merge servers: parse existing .mcp.json")
	}
	if len(available) == 0 && !doc.Exists() {
		return nil, nil, nil
	}
	var pruned bool
	pruned, clashed, err = mergeServers(doc, repoDir, rendered)
	if err != nil {
		return nil, nil, fmt.Errorf("merge servers: %w", err)
	}
	if len(rendered) == 0 && !pruned {
		return nil, clashed, nil
	}
	if err = recordPriorState(repoDir); err != nil {
		return nil, nil, err
	}
	if err = doc.Save(); err != nil {
		return nil, nil, fmt.Errorf("save %q: %w", path, err)
	}
	if err = ignore.Ensure(repoDir, ".mcp.json"); err != nil {
		return nil, nil, fmt.Errorf("ensure mcp gitignore: %w", err)
	}
	for _, srv := range available {
		if _, kept := rendered[srv.Name]; kept {
			wired = append(wired, srv.Name)
		}
	}
	return wired, clashed, nil
}

func Inventory(repoDir string) (ours, foreign []string, err error) {
	var doc *jsondoc.Document
	doc, err = jsondoc.Load(filepath.Join(repoDir, ".mcp.json"))
	if err != nil {
		return nil, nil, jsondoc.PrefixParse(err, "parse existing .mcp.json")
	}
	var servers map[string]json.RawMessage
	servers, err = jsondoc.Section[map[string]json.RawMessage](doc, "mcpServers")
	if err != nil {
		return nil, nil, jsondoc.PrefixParse(err, "parse existing mcpServers")
	}
	for _, name := range mcpserver.ManagedNames() {
		raw, present := servers[name]
		switch {
		case !present:
		case isOurs(name, raw, repoDir):
			ours = append(ours, name)
		default:
			foreign = append(foreign, name)
		}
	}
	return ours, foreign, nil
}

func renderServers(
	repoDir string, servers []mcpserver.Server,
) (map[string]json.RawMessage, error) {
	rendered := make(map[string]json.RawMessage, len(servers))
	for _, srv := range servers {
		args := srv.Args
		if args == nil {
			args = []string{}
		}
		raw, err := json.Marshal(serverEntry{
			Command: srv.Command, Args: args, Cwd: repoDir,
			Env: srv.Env, AlwaysLoad: srv.AlwaysLoad,
		})
		if err != nil {
			return nil, fmt.Errorf("marshal mcp server %q: %w", srv.Name, err)
		}
		rendered[srv.Name] = raw
	}
	return rendered, nil
}

func mergeServers(
	doc *jsondoc.Document, repoDir string, servers map[string]json.RawMessage,
) (pruned bool, clashed []string, err error) {
	var merged map[string]json.RawMessage
	merged, err = jsondoc.Section[map[string]json.RawMessage](doc, "mcpServers")
	if err != nil {
		return false, nil, jsondoc.PrefixParse(err, "parse existing mcpServers")
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
	}
	// A user's own server under one of our names is theirs to keep: it is neither
	// overwritten here nor removed later.
	for _, name := range slices.Sorted(maps.Keys(servers)) {
		if raw, present := merged[name]; present && !isOurs(name, raw, repoDir) {
			clashed = append(clashed, name)
			delete(servers, name)
		}
	}
	// A managed entry of ours that this plan no longer wires is stale; a user's is left alone.
	for _, name := range mcpserver.ManagedNames() {
		raw, present := merged[name]
		if _, keep := servers[name]; present && !keep && isOurs(name, raw, repoDir) {
			delete(merged, name)
			pruned = true
		}
	}
	maps.Copy(merged, servers)
	return pruned, clashed, jsondoc.SetSection(doc, "mcpServers", merged)
}
