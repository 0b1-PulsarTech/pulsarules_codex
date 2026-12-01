package findings

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func sizeFindings(count int) []finding.Finding {
	hits := make([]finding.Finding, 0, count)
	for idx := range count {
		hits = append(hits, finding.Finding{
			AnalyzerID:  "file-size",
			Severity:    finding.SeverityWarning,
			Message:     fmt.Sprintf("file %d is too long", idx),
			File:        fmt.Sprintf("internal/f%d.go", idx),
			Line:        idx + 1,
			Suggestion:  "split it",
			RuleSummary: "Keep files under one concept. Second sentence stays out.",
		})
	}
	return hits
}

func TestReport_TextCompact(t *testing.T) {
	t.Parallel()

	mixed := append(sizeFindings(2), unlocatedFinding())
	testCases := []struct {
		name     string
		findings []finding.Finding
		limit    int
		want     string
	}{
		{
			name:     "one group prints rule and hint once then a tail",
			findings: sizeFindings(4),
			limit:    2,
			want: "[WARNING] file-size: 4 finding(s)\n" +
				"  rule: Keep files under one concept.\n" +
				"  hint: split it\n" +
				"  internal/f0.go:1 file 0 is too long\n" +
				"  internal/f1.go:2 file 1 is too long\n" +
				"  ... and 2 more\n",
		},
		{
			name:     "a group within the limit has no tail",
			findings: sizeFindings(1),
			limit:    5,
			want: "[WARNING] file-size: 1 finding(s)\n" +
				"  rule: Keep files under one concept.\n" +
				"  hint: split it\n" +
				"  internal/f0.go:1 file 0 is too long\n",
		},
		{
			name:     "groups list the worst severity first and unlocated ones bare",
			findings: mixed,
			limit:    5,
			want: "[ERROR] commit-lint: 1 finding(s)\n" +
				"  missing emoji\n" +
				"[WARNING] file-size: 2 finding(s)\n" +
				"  rule: Keep files under one concept.\n" +
				"  hint: split it\n" +
				"  internal/f0.go:1 file 0 is too long\n" +
				"  internal/f1.go:2 file 1 is too long\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Report{Findings: testCase.findings}.Text(Compact(testCase.limit), "")
			if got != testCase.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, testCase.want)
			}
		})
	}
}

func TestReport_TextHookCompact(t *testing.T) {
	t.Parallel()

	mixed := append(sizeFindings(3), unlocatedFinding())
	want := "  [error] commit-lint: 1 finding(s)\n" +
		"    missing emoji\n" +
		"  [warning] file-size: 3 finding(s)\n" +
		"    hint: split it\n" +
		"    internal/f0.go:1 file 0 is too long\n" +
		"    internal/f1.go:2 file 1 is too long\n" +
		"    ... and 1 more\n"
	got := Report{Findings: mixed}.Text(HookCompact(2), "")
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReport_TextCompactIsSmaller(t *testing.T) {
	t.Parallel()

	report := Report{Findings: sizeFindings(300)}
	full := len(report.Text(CLI(), ""))
	compact := len(report.Text(Compact(5), ""))
	if compact*10 > full {
		t.Fatalf("compact %d bytes is not 10x smaller than full %d", compact, full)
	}
	if !strings.Contains(report.Text(Compact(5), ""), "... and 295 more") {
		t.Fatalf("tail missing")
	}
}
