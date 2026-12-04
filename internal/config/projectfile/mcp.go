package projectfile

import (
	"cmp"
	"maps"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

func (entry MCPEntry) Settings() mcpserver.Settings {
	if len(entry.Servers) == 0 {
		return nil
	}
	settings := make(mcpserver.Settings, len(entry.Servers))
	for name, server := range entry.Servers {
		var languages []language.ID
		for _, raw := range server.Languages {
			languages = append(languages, language.ID(raw))
		}
		settings[name] = mcpserver.Setting{
			Disabled:   server.Enabled != nil && !*server.Enabled,
			Version:    server.Version,
			AlwaysLoad: server.AlwaysLoad,
			Languages:  languages,
			Runtime:    server.Runtime,
		}
	}
	return settings
}

type MCPEntry struct {
	Tracker         bool                   `yaml:"tracker"`
	TrackerServer   *string                `yaml:"tracker_server"`
	TrackerURLEnv   *string                `yaml:"tracker_url_env"`
	TrackerTokenEnv *string                `yaml:"tracker_token_env"`
	Servers         map[string]ServerEntry `yaml:"servers"`
}

type ServerEntry struct {
	Enabled    *bool    `yaml:"enabled"`
	Version    string   `yaml:"version"`
	AlwaysLoad *bool    `yaml:"always_load"`
	Languages  []string `yaml:"languages"`
	Runtime    string   `yaml:"runtime"`
}

func (entry MCPEntry) Names() trackername.Names {
	return trackername.Names{
		Server:   deref(entry.TrackerServer),
		URLEnv:   deref(entry.TrackerURLEnv),
		TokenEnv: deref(entry.TrackerTokenEnv),
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (entry MCPEntry) Overlaid(private MCPEntry) MCPEntry {
	return MCPEntry{
		Tracker:         entry.Tracker || private.Tracker,
		TrackerServer:   cmp.Or(private.TrackerServer, entry.TrackerServer),
		TrackerURLEnv:   cmp.Or(private.TrackerURLEnv, entry.TrackerURLEnv),
		TrackerTokenEnv: cmp.Or(private.TrackerTokenEnv, entry.TrackerTokenEnv),
		Servers:         overlaidServers(entry.Servers, private.Servers),
	}
}

func (entry ServerEntry) overlaid(private ServerEntry) ServerEntry {
	merged := ServerEntry{
		Enabled:    cmp.Or(private.Enabled, entry.Enabled),
		Version:    cmp.Or(private.Version, entry.Version),
		AlwaysLoad: cmp.Or(private.AlwaysLoad, entry.AlwaysLoad),
		Languages:  entry.Languages,
		Runtime:    cmp.Or(private.Runtime, entry.Runtime),
	}
	if len(private.Languages) > 0 {
		merged.Languages = private.Languages
	}
	return merged
}

func overlaidServers(base, private map[string]ServerEntry) map[string]ServerEntry {
	if len(base) == 0 && len(private) == 0 {
		return nil
	}
	merged := maps.Clone(base)
	if merged == nil {
		merged = map[string]ServerEntry{}
	}
	for name, entry := range private {
		merged[name] = merged[name].overlaid(entry)
	}
	return merged
}
