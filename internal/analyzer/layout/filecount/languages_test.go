package filecount

import (
	"slices"
	"testing"
)

func TestAnalyzeDefaultLanguages(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"app/svc/a.py":        "x = 1\n",
		"app/svc/b.py":        "x = 1\n",
		"app/svc/c.py":        "x = 1\n",
		"app/svc/d_test.py":   "x = 1\n",
		"web/lib/a.ts":        "export const a = 1;\n",
		"web/lib/b.ts":        "export const b = 1;\n",
		"web/lib/c.js":        "export const c = 1;\n",
		"web/lib/d.svelte":    "<p>d</p>\n",
		"web/lib/e.test.ts":   "export {};\n",
		"web/small/a.ts":      "export const a = 1;\n",
		"web/small/notes.txt": "x",
	}
	testCases := []struct {
		name    string
		changed []string
		want    []string
	}{
		{
			name:    "python counts non-test files",
			changed: []string{"app/svc/a.py"},
			want:    []string{"app/svc/a.py:1:package app/svc has 3 non-test source files, max 2"},
		},
		{
			name:    "script languages count together",
			changed: []string{"web/lib/a.ts"},
			want:    []string{"web/lib/a.ts:1:package web/lib has 4 non-test source files, max 2"},
		},
		{name: "a small directory stays quiet", changed: []string{"web/small/a.ts"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := buildCtx(t, files, testCase.changed, map[string]any{"max_files": 2})
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, hit.File+":1:"+hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}
