package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func pythonSource(body string) string {
	return "def run(exc, mirror, terror, event, reply, password, result, other):\n" + body + "\n"
}

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []int
	}{
		{
			name:   "str equality",
			source: pythonSource("    if str(exc) == \"not found\":\n        pass"),
			want:   []int{2},
		},
		{
			name:   "membership and startswith",
			source: pythonSource("    if \"not found\" in str(exc):\n        pass"),
			want:   []int{2},
		},
		{
			name: "local alias and case call",
			source: pythonSource(
				"    text = str(exc).lower()\n    if text == \"not found\":\n        pass",
			),
			want: []int{3},
		},
		{
			name: "caught alias is reported",
			source: "def run():\n" +
				"    try:\n        work()\n" +
				"    except Exception as problem:\n" +
				"        if str(problem) == \"not found\":\n            pass\n",
			want: []int{5},
		},
		{
			name: "module constant is known text",
			source: "NOT_FOUND = \"not found\"\n" +
				"def run(exc):\n    if str(exc) == NOT_FOUND:\n        pass\n",
			want: []int{3},
		},
		{
			name:   "result error chain is reported",
			source: pythonSource("    if result.error.message == \"not found\":\n        pass"),
			want:   []int{2},
		},
		{
			name: "match records its match line",
			source: "def run(exc):\n" +
				"    match str(exc):\n" +
				"        case \"not found\":\n            pass\n",
			want: []int{2},
		},
		{
			name: "mirror, terror, event and reply are silent",
			source: pythonSource(
				"    if str(mirror) == \"not found\":\n        pass\n" +
					"    if terror.message == \"not found\":\n        pass\n" +
					"    if event == \"not found\":\n        pass\n" +
					"    if reply.message == \"not found\":\n        pass",
			),
		},
		{
			name: "parameter and competing text are silent",
			source: pythonSource(
				"    if str(exc) == password:\n        pass\n" +
					"    if str(exc) == \"\":\n        pass\n" +
					"    if str(exc) == str(other):\n        pass",
			),
		},
		{
			name: "out of scope replace and regexp are silent",
			source: "import re\n" +
				"def run(exc):\n" +
				"    str(exc).replace(\"a\", \"b\")\n" +
				"    if re.search(\"x\", str(exc)):\n        pass\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"app/a.py": testCase.source})
			hits := NewAnalyzer().Analyze(ctx)
			checkFindings(t, hits, "app/a.py", testCase.want...)
		})
	}
}
