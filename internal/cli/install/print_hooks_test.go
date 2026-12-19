package install

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
)

func TestPrintHooksBlock(t *testing.T) {
	t.Parallel()

	coordinator := hookset.Coordinator{Dir: "/srv/acme/bots", Tracker: "acme"}
	testCases := []struct {
		name        string
		cfg         installConfig
		coordinator hookset.Coordinator
		want        string
	}{
		{
			"a global coordinator widens the tracker matcher",
			installConfig{global: true, claudeDir: "/srv/acme/.claude"},
			coordinator,
			`"matcher": "mcp__(tracker|acme|acme-[A-Za-z0-9_-]+)__.*"`,
		},
		{
			"no coordinator keeps the default matcher",
			installConfig{global: true, claudeDir: "/srv/acme/.claude"},
			hookset.Coordinator{},
			`"matcher": "mcp__tracker__.*"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var out strings.Builder
			err := printHooksBlock(&out, testCase.cfg, []string{"claude"}, testCase.coordinator)
			if err != nil {
				t.Fatalf("printHooksBlock: %v", err)
			}
			if !strings.Contains(out.String(), testCase.want) {
				t.Errorf("printed block lacks %s:\n%s", testCase.want, out.String())
			}
		})
	}
}
