package hook

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func TestNewsOf(t *testing.T) {
	t.Parallel()

	hit := func(file string, line int, message string) finding.Finding {
		return finding.Finding{
			AnalyzerID: "file-size", Severity: finding.SeverityWarning,
			File: file, Line: line, Message: message,
		}
	}
	first := findings.Report{Findings: []finding.Finding{hit("a.go", 3, "182 lines, max 180")}}
	testCases := []struct {
		name   string
		second findings.Report
		want   string
	}{
		{name: "the same finding", second: first},
		{
			name: "the same finding on another line",
			second: findings.Report{
				Findings: []finding.Finding{hit("a.go", 9, "182 lines, max 180")},
			},
		},
		{
			name: "the same finding with another number",
			second: findings.Report{
				Findings: []finding.Finding{hit("a.go", 3, "190 lines, max 180")},
			},
		},
		{
			name: "the same message in another file",
			second: findings.Report{
				Findings: []finding.Finding{hit("b.go", 3, "182 lines, max 180")},
			},
			want: "\nGovernance checks:\n  [warning] file-size: 1 finding(s)\n" +
				"    b.go:3 182 lines, max 180\n",
		},
		{
			name: "a second finding with the same words",
			second: findings.Report{Findings: []finding.Finding{
				hit("a.go", 3, "182 lines, max 180"), hit("a.go", 8, "182 lines, max 180"),
			}},
			want: "\nGovernance checks:\n  [warning] file-size: 1 finding(s)\n" +
				"    a.go:8 182 lines, max 180\n" +
				"  1 finding(s) told earlier in this session are still open\n",
		},
		{
			name:   "a part that was not checked",
			second: findings.Report{Gaps: []string{"1 dart files could not be read: boom"}},
			want:   "\nGovernance checks:\n  not checked: 1 dart files could not be read: boom\n",
		},
		{name: "nothing found"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			told := map[string]bool{}
			isNew := func(key string) bool {
				wasTold := told[key]
				told[key] = true
				return !wasTold
			}
			if got := newsOf(first, isNew); got == "" {
				t.Fatal("the first report is silent")
			}
			if got := newsOf(testCase.second, isNew); got != testCase.want {
				t.Errorf("newsOf() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWithNote_ToldOnce(t *testing.T) {
	t.Parallel()

	const note = "  gofmt: a.go is not formatted; run gofmt -w\n"
	found := withNote(summarize(findings.Report{}), "gofmt\x00a.go", note)
	isFirst := true
	isNew := func(string) bool {
		wasFirst := isFirst
		isFirst = false
		return wasFirst
	}
	const want = "\nGovernance checks:\n" + note
	if got := found.News(isNew); got != want || found.Text != want || found.Total != 1 {
		t.Fatalf("first = %q, found = %+v, want %q once", got, found, want)
	}
	if got := found.News(isNew); got != "" {
		t.Errorf("second = %q, want silence", got)
	}
}
