package examplecompile

import (
	"os/exec"
	"strings"
	"testing"
)

func TestRunWithRealTools(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		tool    string
		lang    Lang
		good    string
		bad     string
		wantMsg string
	}{
		{
			"tsgo", "tsgo", TypeScript,
			"const count: number = 1;\nconsole.log(count);",
			"const count: number = 'one';",
			"not assignable",
		},
		{
			"ruff", "ruff", Python,
			"import json\n\nprint(json.dumps({}))",
			"import json",
			"imported but unused",
		},
		{
			"dart analyze", "dart", Dart,
			"int twice(int n) => n * 2;",
			"int twice(int n) => 'x';",
			"can't be returned",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, err := exec.LookPath(testCase.tool); err != nil {
				t.Skipf("%s not installed", testCase.tool)
			}
			good := Example{Lang: testCase.lang, Text: testCase.good, Locate: at}
			bad := Example{Lang: testCase.lang, Text: testCase.bad, Locate: at}
			got := Run(Options{Scratch: t.TempDir()}, []Example{good, bad})
			if len(got) != 1 || !strings.Contains(got[0], testCase.wantMsg) {
				t.Errorf("problems = %q, want one containing %q", got, testCase.wantMsg)
			}
		})
	}
}
