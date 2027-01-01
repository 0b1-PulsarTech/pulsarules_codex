package findings

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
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
		{
			AnalyzerID: "golangci-lint/errcheck", Tool: "golangci-lint",
			Severity: finding.SeverityWarning, File: "pkg/a.go", Line: 9,
			Message: "Error return value is not checked",
		},
		{
			AnalyzerID: "golangci-lint/errcheck", Tool: "golangci-lint",
			Severity: finding.SeverityWarning, File: "pkg/a.go", Line: 20,
			Message: "Error return value is not checked",
		},
		{
			AnalyzerID: "shellcheck/sc2086", Tool: "shellcheck",
			Severity: finding.SeverityWarning, File: "run.sh", Line: 4,
			Message: "Double quote to prevent globbing", RuleSummary: "Quote variables.",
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

func TestReport_SARIF_RunsRulesAndCategories(t *testing.T) {
	t.Parallel()

	got, err := sarifFixture().SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	var doc sarifLog
	if err = json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	type runShape struct {
		Driver   string
		Category string
		Rules    []string
	}
	shapes := make([]runShape, 0, len(doc.Runs))
	for _, run := range doc.Runs {
		shape := runShape{Driver: run.Tool.Driver.Name, Category: run.AutomationDetails.ID}
		for _, rule := range run.Tool.Driver.Rules {
			shape.Rules = append(shape.Rules, rule.ID)
		}
		shapes = append(shapes, shape)
	}
	want := []runShape{
		{"pulsarules", "pulsarules/", []string{"commit-lint", "doc-comment", "file-size"}},
		{"golangci-lint", "pulsarules/golangci-lint/", []string{"errcheck"}},
		{"shellcheck", "pulsarules/shellcheck/", []string{"sc2086"}},
	}
	if !reflect.DeepEqual(shapes, want) {
		t.Errorf("runs = %+v, want %+v", shapes, want)
	}
}

func TestReport_SARIF_FingerprintsSurviveLineShifts(t *testing.T) {
	t.Parallel()

	shifted := sarifFixture()
	for index := range shifted.Findings {
		if shifted.Findings[index].Line > 0 {
			shifted.Findings[index].Line += 100
		}
	}
	first := fingerprints(t, sarifFixture())
	second := fingerprints(t, shifted)
	if !slices.Equal(first, second) {
		t.Errorf("line shift changed fingerprints:\n%v\n%v", first, second)
	}
	if len(first) == 0 || slices.Contains(first, "") {
		t.Fatalf("results without a fingerprint: %v", first)
	}
	if first[len(first)-1] == first[len(first)-2] {
		t.Errorf("identical results share a fingerprint: %v", first)
	}
}

func fingerprints(t *testing.T, report Report) []string {
	t.Helper()
	got, err := report.SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	var doc sarifLog
	if err = json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var out []string
	for _, run := range doc.Runs {
		for _, result := range run.Results {
			out = append(out, result.PartialFingerprints["primaryLocationLineHash"])
		}
	}
	return out
}

func TestReport_SARIF_SaysWhatWasNotRead(t *testing.T) {
	t.Parallel()

	gap := "1 dart files could not be read: boom"
	got, err := Report{Gaps: []string{gap}}.SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	var doc sarifLog
	if err = json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := []sarifInvocation{{
		Notifications: []sarifNotification{{
			Level: "error", Message: sarifMessage{Text: "not checked: " + gap},
		}},
	}}
	if !reflect.DeepEqual(doc.Runs[0].Invocations, want) {
		t.Errorf("Invocations = %+v, want %+v", doc.Runs[0].Invocations, want)
	}
}
