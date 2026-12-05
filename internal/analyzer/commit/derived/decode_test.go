package derived

import (
	"testing"
)

func TestDecode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          any
		wantPairs    int
		wantProblems bool
	}{
		{"empty list", []any{}, 0, false},
		{
			"one pair",
			[]any{map[string]any{"source": "api/*.proto", "generated": []any{"gen/*.go"}}},
			1, false,
		},
		{"not a list", "proto", 0, true},
		{"entry without globs", []any{map[string]any{}}, 0, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			pairs, problem := Decode(testCase.raw)
			if len(pairs) != testCase.wantPairs || (problem != "") != testCase.wantProblems {
				t.Fatalf("pairs = %d, problem = %q", len(pairs), problem)
			}
		})
	}
}
