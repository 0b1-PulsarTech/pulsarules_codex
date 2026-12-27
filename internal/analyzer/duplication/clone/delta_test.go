package clone

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze_ConfigProblemIsAWarning(t *testing.T) {
	t.Parallel()

	ctx := goContext(copies(helperBody, "aa", "bb", "cc"))
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: pass.ParamSet{"min_packages": 1}},
	}}
	found := NewAnalyzer().Analyze(ctx)
	if len(found) != 1 || found[0].Severity != finding.SeverityWarning {
		t.Fatalf("findings = %+v, want one warning", found)
	}
	if strings.Contains(found[0].Message, ID) {
		t.Fatalf("message %q repeats the analyzer id the report already prints", found[0].Message)
	}
}

func TestAnalyze_FindingIsAWarning(t *testing.T) {
	t.Parallel()

	found := NewAnalyzer().Analyze(goContext(copies(helperBody, "aa", "bb")))
	if len(found) != 2 {
		t.Fatalf("findings = %+v, want two", found)
	}
	for _, item := range found {
		if item.Severity != finding.SeverityWarning {
			t.Fatalf("severity = %q, want warning", item.Severity)
		}
	}
}

func TestAnalyze_SuggestionCapsTheSiteList(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		count int
		want  string
	}{
		{"five others fit", 6, "bb/bb.go:5, cc/cc.go:5, dd/dd.go:5, ee/ee.go:5, ff/ff.go:5"},
		{
			"seven others are capped",
			8,
			"bb/bb.go:5, cc/cc.go:5, dd/dd.go:5, ee/ee.go:5, ff/ff.go:5, and 2 more",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names := []string{"aa", "bb", "cc", "dd", "ee", "ff", "gg", "hh"}[:testCase.count]
			found := NewAnalyzer().Analyze(goContext(copies(helperBody, names...)))
			if len(found) != testCase.count {
				t.Fatalf("got %d findings, want %d", len(found), testCase.count)
			}
			want := fmt.Sprintf(
				"move the helper into one shared home and import it; other sites: %s",
				testCase.want,
			)
			if found[0].Suggestion != want {
				t.Fatalf("got %q, want %q", found[0].Suggestion, want)
			}
		})
	}
}
