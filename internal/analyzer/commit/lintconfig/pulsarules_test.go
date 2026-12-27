package lintconfig

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestPulsarulesWeakened(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		base    string
		staged  string
		want    []string
		wantErr bool
	}{
		{
			name:   "analyzer disabled",
			staged: "analyzers:\n  naming:\n    enabled: false\n",
			want:   []string{"analyzers.naming: disables the analyzer"},
		},
		{
			name:   "already disabled stays quiet",
			base:   "analyzers:\n  naming:\n    enabled: false\n",
			staged: "analyzers:\n  naming:\n    enabled: false\n",
		},
		{
			name:   "severity off",
			staged: "analyzers:\n  naming:\n    severity: \"off\"\n",
			want:   []string{"analyzers.naming: sets severity off"},
		},
		{
			name:   "severity downgrade",
			base:   "analyzers:\n  naming:\n    severity: error\n",
			staged: "analyzers:\n  naming:\n    severity: warning\n",
			want:   []string{"analyzers.naming: downgrades severity from error to warning"},
		},
		{
			name:   "severity upgrade is fine",
			base:   "analyzers:\n  naming:\n    severity: info\n",
			staged: "analyzers:\n  naming:\n    severity: error\n",
		},
		{
			name:   "new override to warning",
			staged: "analyzers:\n  naming:\n    severity: warning\n",
			want:   []string{"analyzers.naming: overrides severity to warning"},
		},
		{
			name:   "new error override is fine",
			staged: "analyzers:\n  naming:\n    severity: error\n",
		},
		{
			name:   "file override disables",
			staged: "overrides:\n  - files: [gen/**]\n    analyzers:\n      file-size:\n        enabled: false\n",
			want:   []string{"overrides[gen/**].file-size: disables the analyzer"},
		},
		{
			name:   "unknown severity ignored",
			staged: "analyzers:\n  naming:\n    severity: loud\n",
		},
		{name: "bad staged yaml", staged: "a: [", wantErr: true},
		{name: "bad base yaml", base: "a: [", staged: "a: 1", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, _, err := paramJudge{}.weakened(testCase.base, testCase.staged)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWeakening_RaisingAReminder(t *testing.T) {
	t.Parallel()

	judge := paramJudge{severities: func(analyzerID string) (finding.Severity, bool) {
		return finding.SeverityReminder, analyzerID == "loose-dict"
	}}
	got, narrow, err := judge.weakened(
		"", "analyzers:\n  loose-dict:\n    severity: warning\n",
	)
	if err != nil {
		t.Fatalf("weakened: %v", err)
	}
	if len(got) != 0 || len(narrow) != 0 {
		t.Fatalf("weakened = %q, narrow = %q, want none", got, narrow)
	}
	repo := fakeRepo{
		numstat: changed(".pulsarules.yaml"),
		head:    map[string]string{},
		staged: map[string]string{
			".pulsarules.yaml": "analyzers:\n  loose-dict:\n    severity: warning\n",
		},
	}
	analyzer := NewAnalyzer(repo).WithSeverities(func(analyzerID string) (finding.Severity, bool) {
		return finding.SeverityReminder, analyzerID == "loose-dict"
	})
	if findings := analyzer.Analyze(nil); len(findings) != 0 {
		t.Fatalf("findings = %+v, want none", findings)
	}
}
