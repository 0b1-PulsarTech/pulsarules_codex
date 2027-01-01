package opencode

import "testing"

func TestVersionWarning(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, output, want string
	}{
		{name: "the supported major", output: "opencode v2.7.0\n"},
		{name: "a later major", output: "3.0.1"},
		{name: "opencode missing or silent"},
		{name: "a development build", output: "opencode dev"},
		{name: "a dated development build", output: "0.0.0-dev-202612"},
		{
			name: "the 1.x line", output: "1.18.29\n",
			want: "opencode plugin: 1.18.29 refuses this plugin, which needs opencode 2.x; " +
				"no agent hook runs there",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := VersionWarning(testCase.output); got != testCase.want {
				t.Errorf("VersionWarning() = %q, want %q", got, testCase.want)
			}
		})
	}
}
