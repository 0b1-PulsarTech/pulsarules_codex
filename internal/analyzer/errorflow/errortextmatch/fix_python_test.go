package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzePythonFix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []int
	}{
		{
			name: "caught code conversion is silent",
			source: "def run():\n" +
				"    try:\n        work()\n" +
				"    except Exception as e:\n" +
				"        if str(e.status_code) == \"404\":\n            pass\n",
		},
		{
			name: "caught direct conversion is reported",
			source: "def run():\n" +
				"    try:\n        work()\n" +
				"    except Exception as e:\n" +
				"        if str(e) == \"not found\":\n            pass\n",
			want: []int{5},
		},
		{
			name: "caught message chain is reported",
			source: "def run():\n" +
				"    try:\n        work()\n" +
				"    except Exception as e:\n" +
				"        if e.status.message == \"404\":\n            pass\n",
			want: []int{5},
		},
		{
			name: "caught code alias is silent",
			source: "def run():\n" +
				"    try:\n        work()\n" +
				"    except Exception as e:\n" +
				"        code = str(e.status_code)\n" +
				"        if code == \"404\":\n            pass\n",
		},
		{
			name: "caught direct alias is reported",
			source: "def run():\n" +
				"    try:\n        work()\n" +
				"    except Exception as e:\n" +
				"        code = str(e)\n" +
				"        if code == \"404\":\n            pass\n",
			want: []int{6},
		},
		{
			name: "branch reassignment reports both tests",
			source: "def run(exc):\n" +
				"    m = str(exc)\n" +
				"    if \"404\" in m:\n" +
				"        m = \"gone\"\n" +
				"    elif \"401\" in m:\n" +
				"        m = \"denied\"\n",
			want: []int{3, 5},
		},
		{
			name: "ternary of the same source is reported",
			source: "def run(exc):\n" +
				"    if (exc.message if hasattr(exc, \"message\") else str(exc)) == \"not found\":\n" +
				"        pass\n",
			want: []int{2},
		},
		{
			name: "ternary of different sources is silent",
			source: "def run(exc, other):\n" +
				"    if (exc.message if hasattr(exc, \"message\") else str(other)) == \"not found\":\n" +
				"        pass\n",
		},
		{
			name: "std error names are silent",
			source: "def run(result):\n" +
				"    if str(result.stdErr) == \"x\":\n        pass\n" +
				"    if str(result.std_err) == \"x\":\n        pass\n" +
				"    if str(result.stderr) == \"x\":\n        pass\n" +
				"    if str(result.ping_err) == \"x\":\n        pass\n" +
				"    if str(result.lastException) == \"x\":\n        pass\n",
			want: []int{8, 10},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"app/a.py": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), "app/a.py", testCase.want...)
		})
	}
}
