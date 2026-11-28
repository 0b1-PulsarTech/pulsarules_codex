package projectfile

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

type MCPEntry struct {
	Tracker         bool    `yaml:"tracker"`
	TrackerServer   *string `yaml:"tracker_server"`
	TrackerURLEnv   *string `yaml:"tracker_url_env"`
	TrackerTokenEnv *string `yaml:"tracker_token_env"`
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
	}
}
