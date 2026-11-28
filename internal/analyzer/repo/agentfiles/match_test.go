package agentfiles

import "testing"

func TestIsAgentPath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want bool
	}{
		{"claude dir file", ".claude/settings.json", true},
		{"nested claude dir", "tools/.claude/skills/x.md", true},
		{"codex dir", ".codex/config.toml", true},
		{"opencode dir", ".opencode/agents/a.md", true},
		{"root claude md", "CLAUDE.md", true},
		{"nested agents md", "docs/AGENTS.md", true},
		{"mcp json", ".mcp.json", true},
		{"opencode json", "opencode.json", true},
		{"template suffix", "knowledge/templates/docs/AGENTS.md.tmpl", false},
		{"lowercase name", "claude.md", true},
		{"mixed case dir", ".Claude/a", true},
		{"upper case dir", "x/.CODEX/a", true},
		{"agents dir", ".agents/skills/x/SKILL.md", true},
		{"cursor dir", ".cursor/rules/a.mdc", true},
		{"file named like dir", ".claude", true},
		{"nested file named like dir", "sub/.codex", true},
		{"gitlink named agents", ".agents", true},
		{"cursor file", ".cursor", true},
		{"opencode file", ".opencode", true},
		{"similar dir", "claude/settings.json", false},
		{"plain go file", "internal/main.go", false},
		{"dir named like a file", "CLAUDE.md/readme.txt", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isAgentPath(testCase.path); got != testCase.want {
				t.Fatalf("isAgentPath(%q) = %v, want %v", testCase.path, got, testCase.want)
			}
		})
	}
}
