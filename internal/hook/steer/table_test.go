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

func TestTable_CommandsAreManagedServers(t *testing.T) {
	t.Parallel()

	for _, row := range Table() {
		t.Run(row.Lang.ID, func(t *testing.T) {
			t.Parallel()

			if !mcpserver.IsManaged(row.Command, row.Command) {
				t.Errorf("row %s command %q is not a managed MCP server", row.Lang.ID, row.Command)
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
