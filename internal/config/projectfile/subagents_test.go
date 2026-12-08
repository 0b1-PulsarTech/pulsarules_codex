package projectfile

import "testing"

func TestValidateSubagents(t *testing.T) {
	t.Parallel()

	runValidateCases(t, []validateCase{
		{"unset", "version: 1\n", ""},
		{
			"valid claude and antigravity",
			"version: 1\nsubagents:\n  models:\n    claude: {fast: sonnet, deep: acme-big}\n" +
				"    antigravity: {standard: acme-pro}\n",
			"",
		},
		{
			"unknown tier",
			"version: 1\nsubagents:\n  models:\n    claude: {huge: sonnet}\n",
			`subagents.models.claude.huge: unknown tier "huge" (want fast, standard or deep)`,
		},
		{
			"unknown host",
			"version: 1\nsubagents:\n  models:\n    vim: {fast: sonnet}\n",
			`subagents.models.vim: unknown host "vim" (want antigravity or claude)`,
		},
		{
			"host without a model key",
			"version: 1\nsubagents:\n  models:\n    codex: {fast: sonnet}\n",
			`subagents.models.codex: unknown host "codex"`,
		},
		{
			"blank id",
			"version: 1\nsubagents:\n  models:\n    claude: {fast: \"  \"}\n",
			"subagents.models.claude.fast: must not be empty",
		},
		{
			"empty id",
			"version: 1\nsubagents:\n  models:\n    claude: {fast: \"\"}\n",
			"subagents.models.claude.fast: must not be empty",
		},
	})
}
