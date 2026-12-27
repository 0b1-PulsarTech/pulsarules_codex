package ascii

import "testing"

func TestIsScreaming(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  bool
	}{
		{"leading underscore", "_MAX", false},
		{"only underscore", "_", false},
		{"non ascii letter", "\u00c9", false},
		{"letters digits underscore", "MAX_2", true},
		{"lowercase", "max", false},
		{"empty", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsScreaming(testCase.input); got != testCase.want {
				t.Fatalf(
					"IsScreaming(%q) = %v, want %v",
					testCase.input, got, testCase.want,
				)
			}
		})
	}
}
