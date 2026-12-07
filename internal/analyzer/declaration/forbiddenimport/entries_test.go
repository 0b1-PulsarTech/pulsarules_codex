package forbiddenimport

import (
	"maps"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze_Entries(t *testing.T) {
	t.Parallel()

	const source = "package a\n\nimport \"regexp\"\n\nvar _ = regexp.MustCompile\n"
	entry := func(extra map[string]any) pass.ParamSet {
		item := map[string]any{"path": "regexp"}
		maps.Copy(item, extra)
		return pass.ParamSet{"imports": []any{item}}
	}
	testCases := []struct {
		name           string
		path           string
		params         pass.ParamSet
		want           int
		wantSuggestion string
	}{
		{
			"message names the replacement", "a.go",
			entry(map[string]any{"message": "use strings"}), 1, "use strings",
		},
		{"no message keeps the default", "a.go", entry(nil), 1, defaultSuggestion},
		{
			"allowed path is skipped", "src/framework/a.go",
			entry(map[string]any{"allow": []any{"src/framework/**"}}), 0, "",
		},
		{
			"other path still flagged", "src/app/a.go",
			entry(map[string]any{"allow": []any{"src/framework/**"}}), 1, defaultSuggestion,
		},
		{
			"plain string beside a map entry", "a.go",
			pass.ParamSet{"imports": []any{"fmt", map[string]any{"path": "regexp"}}},
			1,
			defaultSuggestion,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(t, pass.FileChange{Path: testCase.path}, source, testCase.params)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
			if testCase.want > 0 && got[0].Suggestion != testCase.wantSuggestion {
				t.Fatalf("suggestion = %q, want %q", got[0].Suggestion, testCase.wantSuggestion)
			}
		})
	}
}

func TestSchema_DecodeEntries(t *testing.T) {
	t.Parallel()

	_, problems := schema().Decode(pass.ParamSet{
		paramImports: []any{map[string]any{"message": "no path"}},
	})
	if len(problems) != 1 {
		t.Fatalf("problems = %q, want one", problems)
	}
}
