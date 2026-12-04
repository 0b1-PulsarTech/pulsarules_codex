package projectfile

import (
	"maps"
	"slices"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

func (val *validator) checkMCP(entry MCPEntry) {
	mcp := val.root.Key("mcp")
	val.checkMCPServers(entry.Servers)
	if value := entry.TrackerServer; value != nil {
		switch {
		case *value == "":
			val.fail(mcp.Key("tracker_server"), "must not be empty")
		case !trackername.ValidServer(*value):
			val.fail(mcp.Key("tracker_server"),
				"%q is not a valid server name (want a letter or digit first, then letters, "+
					"digits, - and single _, at most 64)", clip(*value))
		}
	}
	envs := []struct {
		key   string
		value *string
	}{
		{"tracker_url_env", entry.TrackerURLEnv},
		{"tracker_token_env", entry.TrackerTokenEnv},
	}
	for _, env := range envs {
		switch {
		case env.value == nil:
		case *env.value == "":
			val.fail(mcp.Key(env.key), "must not be empty")
		case !trackername.ValidEnv(*env.value):
			val.fail(
				mcp.Key(env.key),
				"%q is not a valid environment variable name (want letters, digits and _, at most 64)",
				clip(*env.value),
			)
		}
	}
}

func (val *validator) checkRuntime(at *strictyaml.Field, name, runtime string) {
	switch {
	case runtime == "":
	case name != "svelte":
		val.fail(at.Key("runtime"), "only the svelte server has a runtime")
	case runtime != mcpserver.RuntimeNode && runtime != mcpserver.RuntimeBun:
		val.fail(at.Key("runtime"), "%q is not a runtime (want node or bun)", clip(runtime))
	}
}

func (val *validator) checkMCPServers(servers map[string]ServerEntry) {
	names := mcpserver.ManagedNames()
	for _, name := range slices.Sorted(maps.Keys(servers)) {
		at := val.root.Key("mcp").Key("servers").Key(name)
		if !slices.Contains(names, name) {
			val.fail(at, "unknown server (want one of %s)", strings.Join(names, ", "))
			continue
		}
		entry := servers[name]
		if version := entry.Version; version != "" &&
			!semver.IsValid("v"+strings.TrimPrefix(version, "v")) {
			val.fail(at.Key("version"),
				"%q is not a version (want a form such as v0.24.0 or 0.0.84)", clip(version))
		}
		val.checkRuntime(at, name, entry.Runtime)
		for idx, raw := range entry.Languages {
			if _, err := detect.ParseLanguage(raw); err != nil {
				val.fail(at.Key("languages").Item(idx), "unknown language %q", clip(raw))
			}
		}
	}
}
