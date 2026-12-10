package spend

import (
	"strings"
	"testing"
)

func mustBuiltin(t *testing.T) Rates {
	t.Helper()

	rates, err := Builtin()
	if err != nil {
		t.Fatalf("Builtin: %v", err)
	}
	return rates
}

func TestBuiltin_RatePerModel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		model              string
		input, output, hit float64
	}{
		{"claude-fable-5-2", 8, 40, 0.20},
		{"claude-mythos-5-2", 8, 40, 0.20},
		{"claude-fable-5-1", 10, 50, 0.25},
		{"claude-mythos-5-1", 10, 50, 0.25},
		{"claude-fable-5", 10, 50, 1},
		{"claude-opus-5-5", 4, 20, 0.20},
		{"claude-opus-5", 5, 25, 0.50},
		{"claude-opus-4-8", 5, 25, 0.50},
		{"claude-opus-4-7", 5, 25, 0.50},
		{"claude-opus-4-6", 5, 25, 0.50},
		{"claude-sonnet-5-5", 2, 10, 0.10},
		{"claude-sonnet-5", 2, 10, 0.20},
		{"claude-sonnet-4-6", 3, 15, 0.30},
		{"claude-haiku-5-5", 0.10, 0.50, 0.01},
		{"claude-haiku-4-5", 1, 5, 0.10},
	}
	rates := mustBuiltin(t)
	if len(rates) != len(testCases) {
		t.Fatalf("builtin has %d models, the table has %d", len(rates), len(testCases))
	}
	for _, testCase := range testCases {
		t.Run(testCase.model, func(t *testing.T) {
			t.Parallel()

			want := Rate{
				Input: testCase.input, Output: testCase.output,
				Cache: CacheRate{
					Read: testCase.hit, Write5m: testCase.input * 1.25, Write1h: testCase.input * 2,
				},
			}
			if got := rates[testCase.model]; got != want {
				t.Fatalf("rate = %+v, want %+v", got, want)
			}
		})
	}
}

func TestRates_MergeKeepsTheFieldsAnOverrideLeavesOut(t *testing.T) {
	t.Parallel()

	got := mustBuiltin(t).Merge(Rates{
		"claude-opus-5-5": {Input: 8},
		"acme-new":        {Input: 2, Output: 6},
	})
	want := Rate{Input: 8, Output: 20, Cache: CacheRate{Read: 0.20, Write5m: 10, Write1h: 16}}
	if got["claude-opus-5-5"] != want {
		t.Fatalf("partial override = %+v, want %+v", got["claude-opus-5-5"], want)
	}
	fresh := Rate{Input: 2, Output: 6, Cache: CacheRate{Write5m: 2.5, Write1h: 4}}
	if got["acme-new"] != fresh {
		t.Fatalf("new model = %+v, want %+v", got["acme-new"], fresh)
	}
}

func TestRates_LookupStripsOnlyADateSuffix(t *testing.T) {
	t.Parallel()

	rates := Rates{"claude-opus-4-7": {Input: 5}}
	testCases := []struct {
		name  string
		model string
		want  bool
	}{
		{"exact", "claude-opus-4-7", true},
		{"dated", "claude-opus-4-7-20260101", true},
		{"unknown suffix", "claude-opus-4-7-preview", false},
		{"short date", "claude-opus-4-7-2026", false},
		{"other model", "claude-opus-4-8", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, got := rates.lookup(testCase.model); got != testCase.want {
				t.Fatalf("lookup(%q) = %v, want %v", testCase.model, got, testCase.want)
			}
		})
	}
}

func TestParseRates_RejectsABadNumber(t *testing.T) {
	t.Parallel()

	if _, err := parseRates("claude-x 1 two 3\n"); err == nil ||
		!strings.Contains(err.Error(), "claude-x") {
		t.Fatalf("parseRates error = %v, want one naming claude-x", err)
	}
}
