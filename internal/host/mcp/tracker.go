package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

const (
	TrackerName = "tracker"
	// Claude Code expands these at load time, so neither value is ever written to disk.
	trackerURL  = "${TRACKER_URL}/mcp"
	trackerAuth = "Bearer ${TRACKER_TOKEN}"
)

type trackerEntry struct {
	Type    string            `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

func UnsetTrackerEnv() []string {
	var unset []string
	for _, name := range []string{"TRACKER_URL", "TRACKER_TOKEN"} {
		if os.Getenv(name) == "" {
			unset = append(unset, name)
		}
	}
	return unset
}

func ownTracker() trackerEntry {
	return trackerEntry{
		Type:    "http",
		URL:     trackerURL,
		Headers: map[string]string{"Authorization": trackerAuth},
	}
}

func isOwnTracker(raw json.RawMessage) bool {
	var entry trackerEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return false
	}
	return entry.Type == "http" && entry.URL == trackerURL &&
		len(entry.Headers) == 1 && entry.Headers["Authorization"] == trackerAuth
}

func WriteTracker(repoDir string, ignore gitignore.Mode) (added bool, err error) {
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
	// A server the user already named tracker is theirs, whatever it points at.
	if _, present := servers[TrackerName]; present {
		return false, nil
	}
	var raw []byte
	raw, err = json.Marshal(ownTracker())
	if err != nil {
		return false, fmt.Errorf("marshal tracker server: %w", err)
	}
	if servers == nil {
		servers = map[string]json.RawMessage{}
	}
	servers[TrackerName] = raw
	if err = jsondoc.SetSection(doc, "mcpServers", servers); err != nil {
		return false, fmt.Errorf("set tracker server: %w", err)
	}
	if err = doc.Save(); err != nil {
		return false, fmt.Errorf("save %q: %w", path, err)
	}
	if err = ignore.Ensure(repoDir, ".mcp.json"); err != nil {
		return false, fmt.Errorf("ensure mcp gitignore: %w", err)
	}
	return true, nil
}
