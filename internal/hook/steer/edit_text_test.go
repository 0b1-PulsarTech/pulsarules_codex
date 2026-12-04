package steer

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/editintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestEditText_NamesTheFindReferencesTool(t *testing.T) {
	t.Parallel()

	steerer := guideSteerer(t, fakeEnv{})
	testCases := []struct {
		id   string
		want string
	}{
		{string(language.Go), "mcp__srv__go_symbol_references"},
		{string(language.Python), "mcp__srv__find_references"},
		{string(language.TypeScript), "mcp__srv__find_references"},
		{string(language.JavaScript), "mcp__srv__find_references"},
		{string(language.Svelte), "mcp__srv__find_references"},
	}
	byID := map[string]Row{}
	for _, row := range Table() {
		byID[row.Lang.ID] = row
	}
	for _, testCase := range testCases {
		t.Run(testCase.id, func(t *testing.T) {
			t.Parallel()

			row, ok := byID[testCase.id]
			if !ok {
				t.Fatalf("no row for %s", testCase.id)
			}
			notice := EditNotice{
				Change: editintent.Change{Kind: editintent.Signature, Old: "a()", New: "a(x)"},
				Row:    row, Server: "srv",
			}
			got, err := steerer.EditText(notice)
			if err != nil {
				t.Fatal(err)
			}
			assertText(t, got, []string{"`" + testCase.want + "`"}, []string{"inspect_symbol"})
		})
	}
}
