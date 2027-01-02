package host

import (
	"slices"
	"strings"
	"testing"
)

func TestOpencodeInstall_VersionWarning(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		version func(string) string
		noHooks bool
		want    bool
	}{
		{name: "opencode 1.x", version: func(string) string { return "1.18.29" }, want: true},
		{name: "opencode 2.x", version: func(string) string { return "opencode v2.7.0" }},
		{name: "no plugin asked", version: func(string) string { return "1.18.29" }, noHooks: true},
		{name: "nobody looked"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := newTestContext(t, t.TempDir(), []string{"go-style"})
			ctx.NoHooks, ctx.InstalledVersion = testCase.noHooks, testCase.version
			report, err := (opencodeTarget{}).Install(ctx)
			if err != nil {
				t.Fatalf("Install: %v", err)
			}
			got := slices.ContainsFunc(report.Warnings, func(line string) bool {
				return strings.Contains(line, "needs opencode 2.x")
			})
			if got != testCase.want {
				t.Errorf(
					"warnings = %q, want a version warning: %v",
					report.Warnings,
					testCase.want,
				)
			}
		})
	}
}
