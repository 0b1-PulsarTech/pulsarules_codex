package banner

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze_ModuleDocstring(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    []string
	}{
		{"one line", "\"\"\"Helpers.\"\"\"\nx = 1\n", []string{"app/doc.py:1"}},
		{"several lines", "\"\"\"Helpers.\n\nMore.\n\"\"\"\nx = 1\n", []string{"app/doc.py:1"}},
		{"after a hashbang", "#!/usr/bin/env python3\n'''Runs.'''\n", []string{"app/doc.py:2"}},
		{
			"another docstring is read",
			"\"\"\"Loads data.\"\"\"\nprint(run.__doc__)\n",
			[]string{"app/doc.py:1"},
		},
		{"printed by the program", "\"\"\"Usage: run.\"\"\"\nprint(__doc__)\n", nil},
		{"string that is assigned", "TEXT = \"\"\"Helpers.\"\"\"\n", nil},
		{"function docstring", "def load():\n    \"\"\"Load it.\"\"\"\n", nil},
		{"string after the code", "import os\n\"\"\"Loose.\"\"\"\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"app/doc.py": testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}
