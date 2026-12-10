package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

func disallowedLine(tb testing.TB, path string) string {
	tb.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read %s: %v", path, err)
	}
	for line := range strings.SplitSeq(string(content), "\n") {
		if strings.HasPrefix(line, "disallowedTools:") {
			return line
		}
	}
	tb.Fatalf("no disallowedTools line in %s", path)
	return ""
}

func TestInstallSubagents_TrackerServerIsNeverDenied(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		tracker trackername.Names
		wired   bool
		server  string
	}{
		{"default tracker name wired", trackername.Names{}, true, "tracker"},
		{"custom tracker name wired", trackername.Names{Server: "acme"}, true, "acme"},
		{"custom tracker name not wired", trackername.Names{Server: "acme"}, false, "acme"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := subagentContext(t, base, "researcher")
			ctx.TrackerMCP = testCase.wired
			ctx.Tracker = testCase.tracker
			if _, err := (claudeTarget{}).Install(ctx); err != nil {
				t.Fatalf("install: %v", err)
			}
			line := disallowedLine(t, filepath.Join(base, ".claude/agents/researcher.md"))
			if strings.Contains(line, "mcp__"+testCase.server) {
				t.Errorf("%s denies the tracker server %q", line, testCase.server)
			}
			if !strings.Contains(line, "mcp__dart") {
				t.Errorf("%s does not deny the undeclared language server dart", line)
			}
		})
	}
}
