package command

import (
	"slices"
	"testing"
)

func TestLintFormatsReportingExits(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		format string
		exit   int
		want   bool
	}{
		{"ruff-check-json", 0, false},
		{"ruff-check-json", 1, true},
		{"ruff-check-json", 2, false},
		{"tsc-text", 0, false},
		{"tsc-text", 1, true},
		{"tsc-text", 2, true},
		{"tsc-text", 3, false},
	}
	for _, testCase := range testCases {
		kind := formats()[testCase.format]
		if got := slices.Contains(kind.reportingExits, testCase.exit); got != testCase.want {
			t.Errorf("%s exit %d reporting = %v, want %v",
				testCase.format, testCase.exit, got, testCase.want)
		}
	}
}
