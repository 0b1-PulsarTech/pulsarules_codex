package findings

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func severities(errors, warnings, infos int) []finding.Finding {
	out := make([]finding.Finding, 0, errors+warnings+infos)
	for range errors {
		out = append(out, finding.Finding{Severity: finding.SeverityError})
	}
	for range warnings {
		out = append(out, finding.Finding{Severity: finding.SeverityWarning})
	}
	for range infos {
		out = append(out, finding.Finding{Severity: finding.SeverityInfo})
	}
	return out
}

func TestReport_Summary(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		report Report
		want   string
	}{
		{name: "nothing at all", report: Report{}, want: "no findings"},
		{
			name:   "nothing reported but some suppressed",
			report: Report{Suppressed: 3},
			want:   "no findings, 3 suppressed in generated files",
		},
		{
			name:   "counts every severity",
			report: Report{Findings: severities(2, 1, 3)},
			want:   "2 error(s), 1 warning(s), 3 info(s)",
		},
		{
			name:   "suppressed count is appended in full",
			report: Report{Findings: severities(0, 1, 0), Suppressed: 353},
			want:   "0 error(s), 1 warning(s), 0 info(s), 353 suppressed in generated files",
		},
		{
			name:   "waived count follows the suppressed one",
			report: Report{Suppressed: 2, Waived: 4},
			want:   "no findings, 2 suppressed in generated files, 4 waived",
		},
		{name: "waived alone", report: Report{Waived: 1}, want: "no findings, 1 waived"},
		{
			name: "reminders have their own count",
			report: Report{Findings: []finding.Finding{
				{Severity: finding.SeverityReminder, IsReminder: true},
				{Severity: finding.SeverityReminder, IsReminder: true},
				{Severity: finding.SeverityWarning},
			}},
			want: "0 error(s), 1 warning(s), 0 info(s), 2 reminder(s)",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.report.Summary(); got != testCase.want {
				t.Errorf("Summary() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestReport_Suppression(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		suppressed int
		want       string
	}{
		{name: "nothing suppressed says nothing", suppressed: 0, want: ""},
		{name: "one is still announced", suppressed: 1, want: "1 suppressed in generated files"},
		{
			name:       "the count is stated in full",
			suppressed: 353,
			want:       "353 suppressed in generated files",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := (Report{Suppressed: testCase.suppressed}).Suppression(); got != testCase.want {
				t.Errorf("Suppression() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestReport_HasErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		findings    []finding.Finding
		isFailOnAny bool
		want        bool
	}{
		{name: "empty", findings: nil, want: false},
		{
			name: "a baseline fails on any warning", isFailOnAny: true,
			findings: severities(0, 1, 0), want: true,
		},
		{
			name: "a baseline does not fail on a reminder", isFailOnAny: true,
			findings: []finding.Finding{
				{Severity: finding.SeverityWarning, IsAboutChange: true, IsReminder: true},
			},
		},
		{
			name: "a baseline fails on a finding about the change", isFailOnAny: true,
			findings: []finding.Finding{
				{Severity: finding.SeverityWarning, IsAboutChange: true},
			},
			want: true,
		},
		{
			name: "a reminder raised to error fails",
			findings: []finding.Finding{
				{Severity: finding.SeverityError, IsReminder: true},
			},
			want: true,
		},
		{name: "warnings and infos are not errors", findings: severities(0, 2, 2), want: false},
		{name: "one error is enough", findings: severities(1, 2, 2), want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := (Report{
				Findings: testCase.findings, FailOnAny: testCase.isFailOnAny,
			}).HasErrors(); got != testCase.want {
				t.Errorf("HasErrors() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestReport_WithoutReminders(t *testing.T) {
	t.Parallel()

	judged := finding.Finding{
		AnalyzerID: "file-size",
		Severity:   finding.SeverityWarning,
		Message:    "w",
	}
	raised := finding.Finding{
		AnalyzerID: "loose-dict", Severity: finding.SeverityError, IsReminder: true, Message: "e",
	}
	reminder := finding.Finding{
		AnalyzerID: "loose-dict",
		Severity:   finding.SeverityReminder,
		IsReminder: true,
		Message:    "r",
	}
	stale := finding.Finding{
		AnalyzerID: "stale-doc", Severity: finding.SeverityWarning, IsReminder: true, Message: "s",
	}
	testCases := []struct {
		name          string
		report        Report
		wantJudged    []finding.Finding
		wantReminders []finding.Finding
	}{
		{name: "empty report"},
		{
			name: "separates configured reminders and keeps stale-doc judged",
			report: Report{
				Findings:   []finding.Finding{judged, reminder, raised, stale},
				Suppressed: 2, Waived: 1, Gaps: []string{"gap"},
			},
			wantJudged:    []finding.Finding{judged, raised, stale},
			wantReminders: []finding.Finding{reminder},
		},
		{
			name:          "only reminders leaves the judged report empty",
			report:        Report{Findings: []finding.Finding{reminder}},
			wantReminders: []finding.Finding{reminder},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			original := slices.Clone(testCase.report.Findings)
			got, reminders := testCase.report.WithoutReminders()
			if !slices.Equal(got.Findings, testCase.wantJudged) {
				t.Errorf("judged findings = %+v, want %+v", got.Findings, testCase.wantJudged)
			}
			if !slices.Equal(reminders, testCase.wantReminders) {
				t.Errorf("reminders = %+v, want %+v", reminders, testCase.wantReminders)
			}
			if !slices.Equal(testCase.report.Findings, original) {
				t.Errorf("WithoutReminders mutated the input findings")
			}
			if got.Suppressed != testCase.report.Suppressed ||
				got.Waived != testCase.report.Waived ||
				!slices.Equal(got.Gaps, testCase.report.Gaps) {
				t.Errorf("report metadata changed: %+v", got)
			}
		})
	}
}
