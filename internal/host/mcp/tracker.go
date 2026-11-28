package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

type trackerEntry struct {
	Type    string            `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

func UnsetTrackerEnv(names trackername.Names) []string {
	names = names.Resolved()
	var unset []string
	for _, name := range []string{names.URLEnv, names.TokenEnv} {
		if os.Getenv(name) == "" {
			unset = append(unset, name)
		}
	}
	return unset
}

func ownTracker(names trackername.Names) trackerEntry {
	// Claude Code expands the ${VAR} references at load time, so no value is ever written to disk.
	return trackerEntry{
		Type:    "http",
		URL:     "${" + names.URLEnv + "}/mcp",
		Headers: map[string]string{"Authorization": "Bearer ${" + names.TokenEnv + "}"},
	}
}

func isOwnShape(raw json.RawMessage) bool {
	var entry trackerEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return false
	}
	base, hasSuffix := strings.CutSuffix(entry.URL, "/mcp")
	token, hasBearer := strings.CutPrefix(entry.Headers["Authorization"], "Bearer ")
	return entry.Type == "http" && len(entry.Headers) == 1 &&
		hasSuffix && isEnvRef(base) && hasBearer && isEnvRef(token)
}

func isEnvRef(text string) bool {
	name, opened := strings.CutPrefix(text, "${")
	name, closed := strings.CutSuffix(name, "}")
	return opened && closed && trackername.ValidEnv(name)
}

func dropOtherOwnEntries(servers map[string]json.RawMessage, keep string) bool {
	dropped := false
	for name, raw := range servers {
		if name != keep && isOwnShape(raw) {
			delete(servers, name)
			dropped = true
		}
	}
	return dropped
}

func WriteTracker(
	repoDir string, names trackername.Names, ignore gitignore.Mode,
) (added bool, err error) {
	names = names.Resolved()
	path := filepath.Join(repoDir, ".mcp.json")
	var doc *jsondoc.Document
	doc, err = jsondoc.Load(path)
	if err != nil {
		return false, jsondoc.PrefixParse(err, "write tracker: parse existing .mcp.json")
	}
	var servers map[string]json.RawMessage
	servers, err = jsondoc.Section[map[string]json.RawMessage](doc, "mcpServers")
	if err != nil {
		return false, jsondoc.PrefixParse(err, "parse existing mcpServers")
	}
	// A rename must not leave the old entry behind: it is ours by shape, under whatever name.
	dropped := dropOtherOwnEntries(servers, names.Server)
	// A server the user already registered under this name is theirs, whatever it points at.
	if _, present := servers[names.Server]; present {
		if !dropped {
			return false, nil
		}
		return false, saveServers(doc, servers, path)
	}
	var raw []byte
	raw, err = json.Marshal(ownTracker(names))
	if err != nil {
		return false, fmt.Errorf("marshal tracker server: %w", err)
	}
	if servers == nil {
		servers = map[string]json.RawMessage{}
	}
	servers[names.Server] = raw
	if err = saveServers(doc, servers, path); err != nil {
		return false, err
	}
	if err = ignore.Ensure(repoDir, ".mcp.json"); err != nil {
		return false, fmt.Errorf("ensure mcp gitignore: %w", err)
	}
	return true, nil
}

func saveServers(
	doc *jsondoc.Document, servers map[string]json.RawMessage, path string,
) error {
	if err := jsondoc.SetSection(doc, "mcpServers", servers); err != nil {
		return fmt.Errorf("set tracker server: %w", err)
	}
	if err := doc.Save(); err != nil {
		return fmt.Errorf("save %q: %w", path, err)
	}
	return nil
}
