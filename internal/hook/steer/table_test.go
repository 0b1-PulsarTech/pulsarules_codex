package steer

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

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
