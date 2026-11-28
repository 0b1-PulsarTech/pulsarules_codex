package message

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze_ToolMention(t *testing.T) {
	t.Parallel()

	terms := []string{"zorbtool"}
	testCases := []struct {
		name  string
		msg   string
		terms []string
		want  bool
	}{
		{"idle without terms", ":wrench: feat: Ask Zorbtool", nil, false},
		{"subject names a tool", ":wrench: feat: Ask Zorbtool", terms, true},
		{"body names a tool", ":wrench: feat: Add it\n\nAsked zorbtool for help", terms, true},
		{"clean message", ":wrench: feat: Add the parser", terms, false},
		{"whole word only", ":wrench: feat: Add zorbtoolette", terms, false},
		{
			"merge branch name is not judged",
			":volcano: Merge branch 'feat/zorbtool-x'",
			terms,
			false,
		},
		{
			"trailer is reported once by its own rule",
			":wrench: feat: Add it\n\nCo-Authored-By: zorbtool",
			terms,
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{CommitMsg: testCase.msg, Config: &pass.AnalysisConfig{
				Analyzers: map[string]pass.AnalyzerConfig{
					"tool-reference": {
						Enabled: true,
						Params:  pass.ParamSet{"terms": testCase.terms},
					},
				},
			}}
			var got bool
			for _, each := range newTestAnalyzer(t).Analyze(ctx) {
				if each.AnalyzerID == "commit-tool-mention" {
					got = true
					if !strings.Contains(each.Message, "references the tool") {
						t.Fatalf("message = %q", each.Message)
					}
				}
			}
			if got != testCase.want {
				t.Fatalf("tool mention reported = %v, want %v", got, testCase.want)
			}
		})
	}
}
