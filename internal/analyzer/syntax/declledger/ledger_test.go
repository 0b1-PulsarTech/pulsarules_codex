package declledger

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestLedger_SettlesOwnersOfPrivateFacts(t *testing.T) {
	t.Parallel()

	ledger := New()
	ledger.Add(syntax.Declaration{Name: "_cache", Private: true})
	ledger.Add(syntax.Declaration{Name: "PUBLIC"})
	ledger.AddOwner("build")
	ledger.Record("_cache", "build")
	ledger.Record("_cache", "build")
	ledger.Record("_cache", "reset")
	ledger.Record("PUBLIC", "build")
	ledger.Settle()
	testCases := []struct {
		name string
		got  []string
		want []string
	}{
		{
			"private fact lists each owner once",
			ledger.Facts()[0].Owners,
			[]string{"build", "reset"},
		},
		{"public fact stays untracked", ledger.Facts()[1].Owners, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if !slices.Equal(testCase.got, testCase.want) {
				t.Fatalf("owners = %q, want %q", testCase.got, testCase.want)
			}
		})
	}
	if !ledger.HasPrivate() || !ledger.IsOwner("build") || ledger.IsOwner("reset") {
		t.Fatalf("private = %v, build owner = %v, reset owner = %v",
			ledger.HasPrivate(), ledger.IsOwner("build"), ledger.IsOwner("reset"))
	}
}
