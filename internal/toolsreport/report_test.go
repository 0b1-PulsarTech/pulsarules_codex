package toolsreport

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func sameRows(got, want []Row) bool {
	return fmt.Sprintf("%+v", got) == fmt.Sprintf("%+v", want)
}

func TestBuild(t *testing.T) {
	t.Parallel()

	turns := []spend.Turn{
		{
			Agent: "reviewer",
			Tools: []string{"Read", "mcp__gopls__go_search", "mcp__lific__get_issue"},
		},
		{Agent: "reviewer", Tools: []string{"Read", "mcp__gopls__go_diagnostics"}},
		{Agent: "scout", Tools: []string{"Grep"}},
		{Agent: "main", Tools: []string{"Bash"}},
	}
	declared := map[string]knowledge.Subagent{
		"reviewer": {MCP: []string{"gopls", "dart"}},
		"scout":    {MCP: []string{}},
	}
	want := []Row{
		{
			Agent: "reviewer", Turns: 2, IsDeclared: true, Declared: []string{"gopls", "dart"},
			Servers:    []Call{{Name: "gopls", Count: 2}, {Name: "lific", Count: 1}},
			Native:     []Call{{Name: "Read", Count: 2}},
			Undeclared: []string{"lific"}, Idle: []string{"dart"},
		},
		{
			Agent: "main", Turns: 1, Native: []Call{{Name: "Bash", Count: 1}},
		},
		{
			Agent: "scout", Turns: 1, IsDeclared: true, Declared: []string{},
			Native: []Call{{Name: "Grep", Count: 1}},
		},
	}
	got := Build(turns, declared, "tracker")
	if !sameRows(got, want) {
		t.Errorf("rows = %+v, want %+v", got, want)
	}
}

func TestBuild_WildcardDeclaresEveryServer(t *testing.T) {
	t.Parallel()

	turns := []spend.Turn{{Agent: "implementer", Tools: []string{"mcp__gopls__go_search"}}}
	declared := map[string]knowledge.Subagent{"implementer": {MCP: []string{knowledge.MCPAll}}}
	want := []Row{{
		Agent: "implementer", Turns: 1, IsDeclared: true, Declared: []string{knowledge.MCPAll},
		Servers: []Call{{Name: "gopls", Count: 1}},
	}}
	got := Build(turns, declared, "tracker")
	if !sameRows(got, want) {
		t.Errorf("rows = %+v, want %+v", got, want)
	}
}

func TestBuild_TrackerServerIsNeverUndeclared(t *testing.T) {
	t.Parallel()

	turns := []spend.Turn{
		{Agent: "scout", Tools: []string{"mcp__acme__get_issue", "mcp__other__x"}},
	}
	declared := map[string]knowledge.Subagent{"scout": {MCP: []string{}}}
	got := Build(turns, declared, "acme")
	if want := []string{"other"}; !slices.Equal(got[0].Undeclared, want) {
		t.Errorf("undeclared = %v, want %v", got[0].Undeclared, want)
	}
}

func TestWriteText(t *testing.T) {
	t.Parallel()

	rows := Build(
		[]spend.Turn{{Agent: "scout", Tools: []string{"Grep", "mcp__gopls__go_search"}}},
		map[string]knowledge.Subagent{"scout": {MCP: []string{"gopls", "dart"}}},
		"tracker",
	)
	var out bytes.Buffer
	if err := WriteText(&out, rows); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	want := "scout (1 turns)\n  declared mcp:   gopls, dart\n  called mcp:     gopls x1\n" +
		"  called native:  Grep x1\n  declared, never called: dart\n  called, not declared:   -\n"
	if out.String() != want {
		t.Errorf("text = %q, want %q", out.String(), want)
	}
}
