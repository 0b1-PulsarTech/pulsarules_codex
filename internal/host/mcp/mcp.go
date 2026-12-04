package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"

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
) (wired []string, err error) {
	var rendered map[string]json.RawMessage
	rendered, err = renderServers(repoDir, available)
	if err != nil {
		return nil, fmt.Errorf("render servers: %w", err)
	}
	path := filepath.Join(repoDir, ".mcp.json")
	var doc *jsondoc.Document
	doc, err = jsondoc.Load(path)
	if err != nil {
		// With nothing to write there is nothing to prune from a file we cannot read either.
		if len(available) == 0 && errors.Is(err, jsondoc.ErrUnparseable) {
			return nil, nil
		}
		return nil, jsondoc.PrefixParse(err, "merge servers: parse existing .mcp.json")
	}
	if len(available) == 0 && !doc.Exists() {
		return nil, nil
	}
	var pruned bool
	pruned, err = mergeServers(doc, repoDir, rendered)
	if err != nil {
		return nil, fmt.Errorf("merge servers: %w", err)
	}
	if len(available) == 0 && !pruned {
		return nil, nil
	}
	if err = doc.Save(); err != nil {
		return nil, fmt.Errorf("save %q: %w", path, err)
	}
	if err = ignore.Ensure(repoDir, ".mcp.json"); err != nil {
		return nil, fmt.Errorf("ensure mcp gitignore: %w", err)
	}
	wired = make([]string, len(available))
	for idx, srv := range available {
		wired[idx] = srv.Name
	}
	return wired, nil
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
) (pruned bool, err error) {
	var merged map[string]json.RawMessage
	merged, err = jsondoc.Section[map[string]json.RawMessage](doc, "mcpServers")
	if err != nil {
		return false, jsondoc.PrefixParse(err, "parse existing mcpServers")
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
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
	return pruned, jsondoc.SetSection(doc, "mcpServers", merged)
}
