package projectfile

import "testing"

func TestValidateMCP(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{"unset", "version: 1\n", ""},
		{
			"valid custom names",
			"version: 1\nmcp: {tracker: true, tracker_server: acme-tracker, " +
				"tracker_url_env: ACME_TRACKER_URL, tracker_token_env: ACME_TRACKER_TOKEN}\n",
			"",
		},
		{
			"server with a space",
			"version: 1\nmcp: {tracker_server: \"acme tracker\"}\n",
			`mcp.tracker_server: "acme tracker" is not a valid server name`,
		},
		{
			"server with a double underscore",
			"version: 1\nmcp: {tracker_server: acme__tracker}\n",
			`mcp.tracker_server: "acme__tracker" is not a valid server name`,
		},
		{
			"url env with a brace",
			"version: 1\nmcp: {tracker_url_env: \"A}B\"}\n",
			`mcp.tracker_url_env: "A}B" is not a valid environment variable name`,
		},
		{
			"empty server",
			"version: 1\nmcp: {tracker_server: \"\"}\n",
			"mcp.tracker_server: must not be empty",
		},
		{
			"empty url env",
			"version: 1\nmcp: {tracker_url_env: \"\"}\n",
			"mcp.tracker_url_env: must not be empty",
		},
		{
			"empty token env",
			"version: 1\nmcp: {tracker_token_env: \"\"}\n",
			"mcp.tracker_token_env: must not be empty",
		},
		{
			"server starting with a hyphen",
			"version: 1\nmcp: {tracker_server: -acme}\n",
			`mcp.tracker_server: "-acme" is not a valid server name`,
		},
		{
			"server starting with an underscore",
			"version: 1\nmcp: {tracker_server: _acme}\n",
			`mcp.tracker_server: "_acme" is not a valid server name`,
		},
		{
			"server of only punctuation",
			"version: 1\nmcp: {tracker_server: \"---\"}\n",
			`mcp.tracker_server: "---" is not a valid server name`,
		},
		{
			"token env starting with a digit",
			"version: 1\nmcp: {tracker_token_env: 9TOKEN}\n",
			`mcp.tracker_token_env: "9TOKEN" is not a valid environment variable name`,
		},
	})
}
