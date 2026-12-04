package steer

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestRow_QualifiedTools(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		row    Row
		server string
		want   []string
	}{
		{
			"two tools",
			Row{Tools: []Tool{{Name: "go_search"}, {Name: "go_package_api"}}},
			"gopls",
			[]string{"mcp__gopls__go_search", "mcp__gopls__go_package_api"},
		},
		{
			"renamed server",
			Row{Tools: []Tool{{Name: "find"}}},
			"acme-nav",
			[]string{"mcp__acme-nav__find"},
		},
		{"no tools", Row{}, "gopls", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.row.QualifiedTools(
				testCase.server,
			); !slices.Equal(
				got,
				testCase.want,
			) {
				t.Errorf("QualifiedTools = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestTable_CommandsComeFromTheManagedServers(t *testing.T) {
	t.Parallel()

	for _, row := range Table() {
		t.Run(row.Lang.ID, func(t *testing.T) {
			t.Parallel()

			server, found := mcpserver.ServerFor(language.ID(row.Lang.ID))
			if !found || row.Command != server.Command {
				t.Errorf("row %s command %q, managed server %q (found %v)",
					row.Lang.ID, row.Command, server.Command, found)
			}
			want := language.Extensions(language.ID(row.Lang.ID))
			if !slices.Equal(row.Lang.Exts, want) {
				t.Errorf("row %s has %v, language table has %v", row.Lang.ID, row.Lang.Exts, want)
			}
		})
	}
}

func TestTable_CoversTheSteeredLanguages(t *testing.T) {
	t.Parallel()

	table := Table()
	ids := make([]language.ID, 0, len(table))
	for _, row := range table {
		ids = append(ids, language.ID(row.Lang.ID))
	}
	slices.Sort(ids)
	if want := hookcfg.Steered(); !slices.Equal(ids, want) {
		t.Errorf("table languages %v, config steers %v", ids, want)
	}
}

func TestTable_AgentLSPLanguagesComeFromTheServerTable(t *testing.T) {
	t.Parallel()

	byID := map[string]Row{}
	for _, row := range Table() {
		byID[row.Lang.ID] = row
	}
	for _, id := range []string{"python", "typescript", "javascript", "rust"} {
		row, ok := byID[id]
		if !ok || row.Command != "agent-lsp" {
			t.Errorf("row %s = %+v (found %v), want an agent-lsp row", id, row, ok)
			continue
		}
		if row.Tools[0].Name != "find_symbol" || row.Rename != "rename_symbol" {
			t.Errorf("row %s tools %v rename %q", id, row.Tools, row.Rename)
		}
	}
	if byID["go"].Rename != "go_rename_symbol" {
		t.Errorf("go rename = %q, want go_rename_symbol", byID["go"].Rename)
	}
	if _, found := byID["svelte"]; found {
		t.Error("svelte has no MCP server and must have no row")
	}
	if !slices.Contains(byID["python"].Lang.Types, "py") {
		t.Errorf("python types = %v, want py among them", byID["python"].Lang.Types)
	}
}
