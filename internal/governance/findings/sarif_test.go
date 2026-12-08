package findings

import (
	"os"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func sarifFixture() Report {
	return Report{Findings: []finding.Finding{
		{
			AnalyzerID: "file-size", Severity: finding.SeverityWarning, File: "pkg/b.go",
			Line: 40, Message: "file is too long", Suggestion: "split it",
			RuleSummary: "Keep files short.",
		},
		{
			AnalyzerID: "commit-lint", Severity: finding.SeverityError,
			Message: "bad subject", RuleSummary: "Subjects follow the convention.",
		},
		{
			AnalyzerID: "doc-comment", Severity: finding.SeverityInfo, File: "pkg/a.go",
			Line: 7, Message: "doc comment on func",
		},
		{
			AnalyzerID: "file-size", Severity: finding.SeverityError, File: "pkg/a.go",
			Message: "file-level finding", RuleSummary: "Keep files short.",
		},
		{
			AnalyzerID: "file-size", Severity: finding.SeverityWarning, File: "pkg/a.go",
			Line: 3, Message: "too long here", RuleSummary: "Keep files short.",
		},
	}}
}

func TestReport_SARIF_Golden(t *testing.T) {
	t.Parallel()

	got, err := sarifFixture().SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	const path = "testdata/sarif_golden.json"
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err = os.WriteFile(path, got, 0o600); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("SARIF differs from %s:\n%s", path, got)
	}
}

func TestReport_SARIF_NoFindingsKeepsEmptyResults(t *testing.T) {
	t.Parallel()

	got, err := Report{}.SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	for _, want := range []string{`"results": []`, `"rules": []`, `"version": "2.1.0"`} {
		if !strings.Contains(string(got), want) {
			t.Errorf("SARIF lacks %s:\n%s", want, got)
		}
	}
}

func TestReport_SARIF_IsDeterministic(t *testing.T) {
	t.Parallel()

	first, err := sarifFixture().SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	reversed := sarifFixture()
	for left, right := 0, len(reversed.Findings)-1; left < right; left, right = left+1, right-1 {
		reversed.Findings[left], reversed.Findings[right] =
			reversed.Findings[right], reversed.Findings[left]
	}
	second, err := reversed.SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	if string(first) != string(second) {
		t.Errorf("order of findings changed the output:\n%s\n%s", first, second)
	}
}
