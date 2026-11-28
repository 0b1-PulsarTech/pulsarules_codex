package projectfile

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"

func (val *validator) checkMCP(entry MCPEntry) {
	mcp := val.root.Key("mcp")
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
