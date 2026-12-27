package kitlayout

import "testing"

type kitCase struct {
	file string
	want bool
}

func TestIsRouteModule(t *testing.T) {
	t.Parallel()

	runKitCases(t, IsRouteModule, []kitCase{
		{"src/routes/+page.ts", true},
		{"src/routes/a/+page.server.dart", true},
		{"src/routes/page.ts", false},
		{"src/+shared/page.ts", false},
	})
}

func TestIsHooksModule(t *testing.T) {
	t.Parallel()

	runKitCases(t, IsHooksModule, []kitCase{
		{"src/hooks.ts", true},
		{"web/src/hooks.client.js", true},
		{"src/hooks.server.ts", true},
		{"src/lib/hooks.ts", false},
		{"hooks.ts", false},
		{"src/hooks.dart", false},
	})
}

func TestIsParamMatcher(t *testing.T) {
	t.Parallel()

	runKitCases(t, IsParamMatcher, []kitCase{
		{"src/params/hex.ts", true},
		{"web/src/params/hex.js", true},
		{"src/lib/params/hex.ts", false},
		{"src/params/sub/hex.ts", false},
		{"src/params/hex.json", false},
	})
}

func runKitCases(t *testing.T, judge func(string) bool, testCases []kitCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.file, func(t *testing.T) {
			t.Parallel()

			if got := judge(testCase.file); got != testCase.want {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}
