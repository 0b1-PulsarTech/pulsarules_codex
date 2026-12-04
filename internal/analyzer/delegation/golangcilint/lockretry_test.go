package golangcilint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type pauses struct{ waited []time.Duration }

func (recorded *pauses) pause(wait time.Duration) {
	recorded.waited = append(recorded.waited, wait)
}

func busyThenFreeScript(t *testing.T, busyRuns int) string {
	t.Helper()

	dir := t.TempDir()
	counter := filepath.Join(dir, "runs")
	script := "#!/bin/sh\n" +
		"echo x >> " + counter + "\n" +
		"if [ \"$(wc -l < " + counter + ")\" -le " + string(rune('0'+busyRuns)) + " ]; then exec sleep 5; fi\n" +
		"echo '{\"Issues\":[]}'\n"
	path := filepath.Join(dir, "lint")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatalf("write script: %v", err)
	}
	return path
}

func TestAnalyze_RetriesAHeldLockBeforeReportingBusy(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		busyRuns   int
		wantBusy   bool
		wantPauses int
	}{
		{name: "free at once", busyRuns: 0, wantBusy: false, wantPauses: 0},
		{name: "free on the retry", busyRuns: 1, wantBusy: false, wantPauses: 1},
		{
			name:       "free on the last retry",
			busyRuns:   lockRetries,
			wantBusy:   false,
			wantPauses: lockRetries,
		},
		{
			name:       "retries run out",
			busyRuns:   lockRetries + 1,
			wantBusy:   true,
			wantPauses: lockRetries,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			recorded := &pauses{}
			analyzer := NewAnalyzer(busyThenFreeScript(t, testCase.busyRuns))
			analyzer.timeout = 100 * time.Millisecond
			analyzer.pause = recorded.pause

			findings := analyzer.Analyze(&pass.Context{ProjectDir: t.TempDir()})

			gotBusy := len(findings) == 1 &&
				strings.HasPrefix(findings[0].Message, "golangci-lint was busy elsewhere")
			if gotBusy != testCase.wantBusy || !gotBusy && len(findings) != 0 {
				t.Fatalf("busy = %v, want %v; findings %+v", gotBusy, testCase.wantBusy, findings)
			}
			if len(recorded.waited) != testCase.wantPauses {
				t.Fatalf("pauses = %v, want %d", recorded.waited, testCase.wantPauses)
			}
		})
	}
}

func TestLockRetry_StaysWellUnderTheHookBudget(t *testing.T) {
	t.Parallel()

	const hookBudget = 60 * time.Second
	if total := lockRetries * lockRetryWait; total > hookBudget/4 {
		t.Fatalf("extra wait %v is not well under the %v hook budget", total, hookBudget)
	}
}
