package claude

import "testing"

func TestVersionWarning(t *testing.T) {
	t.Parallel()

	const old = "Claude Code 2.1.276 does not read AGENTS.md; update to 2.1.277 or later"
	testCases := []struct {
		name   string
		output string
		want   string
	}{
		{name: "the release before", output: "2.1.276 (Claude Code)\n", want: old},
		{
			name: "an older major", output: "1.9.999",
			want: "Claude Code 1.9.999 does not read AGENTS.md; update to 2.1.277 or later",
		},
		{name: "the first that reads it", output: "2.1.277 (Claude Code)"},
		{name: "a later patch", output: "2.1.358"},
		{name: "a later minor", output: "2.2.0"},
		{name: "unreadable", output: "error: node 18.0.0 is too old"},
		{name: "a number no release carries", output: "99999999999999999999.0.0"},
		{name: "no command"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := VersionWarning(testCase.output); got != testCase.want {
				t.Errorf("VersionWarning(%q) = %q, want %q", testCase.output, got, testCase.want)
			}
		})
	}
}
