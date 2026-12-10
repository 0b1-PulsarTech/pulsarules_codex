package mcp

import (
	"slices"
	"testing"
)

func TestMissingWarnings(t *testing.T) {
	t.Parallel()

	uses := []Use{
		{Skill: "a-skill", Server: "gopls"},
		{Skill: "b-skill", Server: "gopls"},
		{Skill: "b-skill", Server: "acme"},
	}
	testCases := []struct {
		name       string
		configured map[string]bool
		want       []string
	}{
		{
			name: "all missing: one line per server",
			want: []string{
				"warning: skill b-skill uses MCP server acme, which this project does not configure",
				"warning: skill a-skill uses MCP server gopls, which this project does not configure",
			},
		},
		{
			name:       "configured server is silent",
			configured: map[string]bool{"gopls": true},
			want: []string{
				"warning: skill b-skill uses MCP server acme, which this project does not configure",
			},
		},
		{name: "all configured", configured: map[string]bool{"gopls": true, "acme": true}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := MissingWarnings(
				uses,
				func(name string) bool { return testCase.configured[name] },
			); !slices.Equal(
				got,
				testCase.want,
			) {
				t.Errorf("MissingWarnings() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestConfiguredServers(t *testing.T) {
	t.Parallel()

	want := []string{"agent-lsp", "dart", "gopls", "svelte"}
	if got := ConfiguredServers(); !slices.Equal(got, want) {
		t.Errorf("ConfiguredServers = %v, want %v", got, want)
	}
}
