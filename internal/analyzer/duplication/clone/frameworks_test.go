package clone

import "testing"

func TestIsFrameworkName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		file, name string
		want       bool
	}{
		{"src/routes/a/+page.ts", "load", true},
		{"src/routes/a/+page.ts", "entries", true},
		{"src/routes/a/+page.ts", "actions", false},
		{"src/routes/a/+page.server.js", "load", true},
		{"src/routes/a/+page.server.ts", "actions", true},
		{"src/routes/+layout.server.ts", "load", true},
		{"src/routes/+layout.ts", "entries", false},
		{"src/routes/a/+server.ts", "QUERY", true},
		{"src/routes/a/+server.ts", "fallback", true},
		{"src/routes/a/+server.ts", "load", false},
		{"src/hooks.server.ts", "handle", true},
		{"src/hooks.server.ts", "handleFetch", true},
		{"src/hooks.server.ts", "handleError", true},
		{"src/hooks.server.ts", "handleValidationError", true},
		{"src/hooks.server.ts", "GET", false},
		{"src/hooks.client.ts", "handleError", true},
		{"src/hooks.client.ts", "init", true},
		{"src/hooks.client.ts", "handleFetch", false},
		{"src/hooks.ts", "reroute", true},
		{"src/hooks.ts", "transport", true},
		{"src/hooks.ts", "handle", false},
		{"src/params/uuid.ts", "match", true},
		{"src/lib/uuid.ts", "match", false},
		{"src/lib/api.ts", "handleError", false},
		{"src/routes/a/+page.svelte", "load", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.file+" "+testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isFrameworkName(testCase.file, testCase.name); got != testCase.want {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}
