package review

import (
	"crypto/rand"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

func TestLedger_Settle(t *testing.T) {
	t.Parallel()

	mark := marker.Mark{Rest: "size"}
	news := func(isTold func(marker.Mark) bool) News {
		if isTold(mark) {
			return News{}
		}
		return News{Text: "size", Tell: []marker.Mark{mark}}
	}
	testCases := []struct {
		name string
		sent string
		want bool
	}{
		{name: "a delivered finding is marked", sent: "header size tail", want: true},
		{name: "a lost finding stays untold"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := marker.Reminders{Session: "ledger-" + rand.Text()}
			t.Cleanup(func() { store.Release("main", []marker.Scope{{}}, nil) })
			var ledger Ledger
			first := ledger.Offer(store, "main", news)
			if second := ledger.Offer(store, "main", news); first != "size" || second != "" {
				t.Fatalf("offers = %q, %q, want the finding once", first, second)
			}
			ledger.Settle(testCase.sent)
			if got := store.Told("main", mark); got != testCase.want {
				t.Errorf("Told() = %v, want %v", got, testCase.want)
			}
		})
	}
}
