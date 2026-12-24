package nolint

import "testing"

func TestCanonicalLinter(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, input, want string }{
		{"current name", "gosec", "gosec"},
		{"old alias", "gas", "gosec"},
		{"merged into staticcheck", "stylecheck", "staticcheck"},
		{"unknown name", "gosek", "gosek"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := canonicalLinter(testCase.input); got != testCase.want {
				t.Errorf("canonicalLinter(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}
