package spendcfg

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
)

func TestEntry_OverlaidAndSpendRates(t *testing.T) {
	t.Parallel()

	base := Entry{Rates: map[string]spend.Rate{"acme-a": {Input: 1}, "acme-b": {Input: 2}}}
	private := Entry{
		Rates: map[string]spend.Rate{"acme-b": {Input: 9, Cache: spend.CacheRate{Read: 1}}},
	}
	got := base.Overlaid(private).SpendRates()
	want := spend.Rates{"acme-a": {Input: 1}, "acme-b": {Input: 9, Cache: spend.CacheRate{Read: 1}}}
	if len(got) != len(want) || got["acme-a"] != want["acme-a"] || got["acme-b"] != want["acme-b"] {
		t.Fatalf("SpendRates() = %v, want %v", got, want)
	}
	if empty := (Entry{}).Overlaid(Entry{}); empty.Rates != nil {
		t.Fatalf("empty overlay = %v, want none", empty)
	}
}

func TestEntry_CheckRejectsNegativeRate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry Entry
		want  bool
	}{
		{"valid", Entry{Rates: map[string]spend.Rate{"acme-a": {Input: 1}}}, false},
		{"negative", Entry{Rates: map[string]spend.Rate{"acme-a": {Output: -1}}}, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			problems := strictyaml.NewProblems("test.yaml")
			testCase.entry.Check(strictyaml.Root(), problems)
			if got := problems.Err() != nil; got != testCase.want {
				t.Fatalf("problem = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestEntry_OverlaidMergesAPartialRateFieldByField(t *testing.T) {
	t.Parallel()

	base := Entry{Rates: map[string]spend.Rate{"acme-b": {Input: 2, Output: 3}}}
	private := Entry{Rates: map[string]spend.Rate{"acme-b": {Input: 9}}}
	got := base.Overlaid(private).Rates["acme-b"]
	if want := (spend.Rate{Input: 9, Output: 3}); got != want {
		t.Fatalf("overlaid rate = %+v, want %+v", got, want)
	}
}
