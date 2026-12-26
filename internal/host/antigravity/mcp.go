package antigravity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

const mcpServersKey = "mcpServers"

type serverEntry struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Cwd     string            `json:"cwd,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

func WriteMCP(
	scope Scope, available []mcpserver.Server, ignore gitignore.Mode,
) (wired, clashed []string, err error) {
	if len(available) == 0 {
		return nil, nil, nil
	}
	doc, loadErr := jsondoc.Load(scope.MCP())
	if loadErr != nil {
		return nil, nil, jsondoc.PrefixParse(loadErr, "parse existing "+MCPFile)
	}
	merged, sectionErr := jsondoc.Section[map[string]json.RawMessage](doc, mcpServersKey)
	if sectionErr != nil {
		return nil, nil, jsondoc.PrefixParse(sectionErr, "parse existing "+mcpServersKey)
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
	}
	for _, srv := range available {
		// A user's own server under a managed name is theirs to keep.
		if raw, present := merged[srv.Name]; present && !isOurs(srv.Name, raw, scope) {
			clashed = append(clashed, srv.Name)
			continue
		}
		raw, marshalErr := json.Marshal(serverEntry{
			Command: srv.Command, Args: append([]string{}, srv.Args...),
			Cwd: scope.Cwd(), Env: srv.Env,
		})
		if marshalErr != nil {
			return nil, nil, fmt.Errorf("marshal mcp server %q: %w", srv.Name, marshalErr)
		}
		merged[srv.Name] = raw
		wired = append(wired, srv.Name)
	}
	if len(wired) == 0 {
		return nil, clashed, nil
	}
	if err = jsondoc.SetSection(doc, mcpServersKey, merged); err != nil {
		return nil, nil, fmt.Errorf("set %s: %w", mcpServersKey, err)
	}
	if err = saveDoc(doc, scope.mcpFile()); err != nil {
		return nil, nil, err
	}
	return wired, clashed, ensureIgnored(scope, ignore)
}

func saveDoc(doc *jsondoc.Document, target tracked) error {
	if err := disk.MakePrivateDir(filepath.Dir(target.file)); err != nil {
		return err
	}
	if err := recordOrigin(target); err != nil {
		return err
	}
	if err := doc.Save(); err != nil {
		return fmt.Errorf("save %q: %w", target.file, err)
	}
	return nil
}

func ensureIgnored(scope Scope, ignore gitignore.Mode) error {
	// The entries carry this machine's repository path, so a project file stays out of git.
	if scope.Global {
		return nil
	}
	if err := ignore.Ensure(scope.Base, ignoredEntries()...); err != nil {
		return fmt.Errorf("ensure mcp gitignore: %w", err)
	}
	return nil
}

func ignoredEntries() []string {
	return []string{ProjectDir + "/" + MCPFile, ProjectDir + "/" + OriginFile}
}

func RemoveMCP(scope Scope) (changed bool, err error) {
	raw, readErr := disk.ReadOptional(scope.MCP())
	if readErr != nil {
		return false, readErr
	}
	// A blank file is one install accepted, and it holds nothing of ours.
	if len(bytes.TrimSpace(raw)) == 0 {
		return false, nil
	}
	doc, loadErr := jsondoc.LoadForRemoval(scope.MCP())
	if loadErr != nil {
		return false, loadErr
	}
	changed, err = jsondoc.StripMap(doc, mcpServersKey, removeOurs(scope))
	if err != nil {
		return false, fmt.Errorf("strip %s: %w", mcpServersKey, err)
	}
	if !changed {
		return false, nil
	}
	if err = settle(doc, scope.mcpFile()); err != nil {
		return false, fmt.Errorf("write mcp config: %w", err)
	}
	if scope.Global {
		return true, nil
	}
	if _, err = gitignore.Remove(scope.Base, ignoredEntries()...); err != nil {
		return false, fmt.Errorf("remove mcp gitignore entry: %w", err)
	}
	return true, nil
}

func removeOurs(scope Scope) func(map[string]json.RawMessage) bool {
	return func(servers map[string]json.RawMessage) bool {
		changed := false
		// A user's own server may share a managed name, so the command must match as well.
		for _, name := range mcpserver.ManagedNames() {
			if raw, present := servers[name]; present && isOurs(name, raw, scope) {
				delete(servers, name)
				changed = true
			}
		}
		return changed
	}
}

func isOurs(name string, raw json.RawMessage, scope Scope) bool {
	var entry serverEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return false
	}
	return mcpserver.IsManaged(name, entry.Command) && sameCwd(entry.Cwd, scope.Cwd())
}

func sameCwd(first, second string) bool {
	if first == "" || second == "" {
		return first == second
	}
	return filepath.Clean(first) == filepath.Clean(second)
}
