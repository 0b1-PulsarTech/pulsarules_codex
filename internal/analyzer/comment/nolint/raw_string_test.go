package nolint

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyzer_Analyze_AfterGoRawString(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		src       string
		wantLines []int
	}{
		{
			"raw string ends at a backslash",
			"package a\n\nvar dir = `C:\\dir\\`\n\n//nolint:gosec\nfunc run() {}\n",
			[]int{5},
		},
		{
			"raw string ends at a slash backslash",
			"package a\n\nvar sep = `/\\`\n\nfunc run() {} //nolint\n",
			[]int{5},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{
				Syntax:       lexed("a.go", []byte(testCase.src)),
				ChangedFiles: []pass.FileChange{{Path: "a.go", Extension: ".go"}},
			}
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != len(testCase.wantLines) {
				t.Fatalf("got %v, want lines %v", got, testCase.wantLines)
			}
			for idx, line := range testCase.wantLines {
				if got[idx].Line != line {
					t.Errorf("finding %d line = %d, want %d", idx, got[idx].Line, line)
				}
			}
		})
	}
}
