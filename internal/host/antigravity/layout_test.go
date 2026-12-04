package antigravity

import "testing"

func TestScopePaths(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                       string
		scope                      Scope
		wantRoot, wantSkills       string
		wantRule, wantMCP, wantCwd string
	}{
		{
			name:       "global lives under the user config dir",
			scope:      Scope{Base: "/work/acme", Global: true},
			wantRoot:   "/work/acme/.gemini/config",
			wantSkills: "/work/acme/.gemini/config/skills",
			wantRule:   "/work/acme/.gemini/config/rules/pulsarules.md",
			wantMCP:    "/work/acme/.gemini/config/mcp_config.json",
			wantCwd:    "",
		},
		{
			name:       "project lives under .agents",
			scope:      Scope{Base: "/work/acme"},
			wantRoot:   "/work/acme/.agents",
			wantSkills: "/work/acme/.agents/skills",
			wantRule:   "/work/acme/.agents/rules/pulsarules.md",
			wantMCP:    "/work/acme/.agents/mcp_config.json",
			wantCwd:    "/work/acme",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := testCase.scope
			if got.Root() != testCase.wantRoot || got.Skills() != testCase.wantSkills ||
				got.Rule() != testCase.wantRule || got.MCP() != testCase.wantMCP ||
				got.Cwd() != testCase.wantCwd {
				t.Errorf("paths = %q %q %q %q %q, want %q %q %q %q %q",
					got.Root(), got.Skills(), got.Rule(), got.MCP(), got.Cwd(),
					testCase.wantRoot, testCase.wantSkills, testCase.wantRule,
					testCase.wantMCP, testCase.wantCwd)
			}
		})
	}
}
