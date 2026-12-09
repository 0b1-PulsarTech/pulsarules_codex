package findings

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestReport_SARIF_MergesRunsPastTheGitHubLimit(t *testing.T) {
	t.Parallel()

	report := Report{Findings: []finding.Finding{
		{AnalyzerID: "file-size", Severity: finding.SeverityWarning, Message: "long"},
	}}
	for index := range 25 {
		tool := fmt.Sprintf("tool%02d", index)
		report.Findings = append(report.Findings, finding.Finding{
			AnalyzerID: tool + "/rule", Tool: tool, Severity: finding.SeverityWarning,
			File: "a.sh", Line: 1, Message: "m",
		})
	}
	got, err := report.SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	var doc sarifLog
	if err = json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	total := 0
	for _, run := range doc.Runs {
		total += len(run.Results)
	}
	last := doc.Runs[len(doc.Runs)-1]
	if len(doc.Runs) != 20 || last.Tool.Driver.Name != "delegated" || total != 26 {
		t.Fatalf(
			"runs = %d, last = %q, results = %d, want 20, delegated, 26",
			len(doc.Runs), last.Tool.Driver.Name, total,
		)
	}
	if id := last.Results[0].RuleID; id != "tool18/rule" {
		t.Errorf("merged rule id = %q, want the tool-qualified tool18/rule", id)
	}
}
