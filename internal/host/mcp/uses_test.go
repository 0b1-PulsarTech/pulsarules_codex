package mcp

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestServersIn(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{name: "none", body: "plain text"},
		{name: "one tool", body: "call mcp__acme__list_items now", want: []string{"acme"}},
		{
			name: "deduped and sorted",
			body: "mcp__zed__a mcp__acme__b mcp__zed__c",
			want: []string{"acme", "zed"},
		},
		{name: "placeholder is not a server", body: "use mcp__<server>__<tool>"},
		{name: "unterminated prefix", body: "mcp__acme"},
		{name: "hyphenated name", body: "mcp__my-srv__go", want: []string{"my-srv"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := serversIn(testCase.body); !slices.Equal(got, testCase.want) {
				t.Errorf("serversIn() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func seedSkill(t *testing.T, skillsDir, id, body string) {
	t.Helper()
	dir := filepath.Join(skillsDir, id)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestUses(t *testing.T) {
	t.Parallel()

	skillsDir := t.TempDir()
	seedSkill(t, skillsDir, "gopls-navigation", "no tool names here")
	seedSkill(t, skillsDir, "tracker", "call mcp__acme__get_briefing first")
	seedSkill(t, skillsDir, "plain", "nothing")
	seedSkill(t, skillsDir, "agent-lsp-navigation", "no tool names here")

	got := Uses(
		skillsDir,
		[]string{"plain", "tracker", "missing", "gopls-navigation", "agent-lsp-navigation"},
	)
	want := []Use{
		{Skill: "tracker", Server: "acme"},
		{Skill: "gopls-navigation", Server: "gopls"},
		{Skill: "agent-lsp-navigation", Server: "agent-lsp"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Uses() = %v, want %v", got, want)
	}
}
