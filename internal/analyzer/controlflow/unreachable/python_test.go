package unreachable

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type pythonWant struct {
	line  int
	token string
}

type pythonCase struct {
	name   string
	source string
	wants  []pythonWant
}

func pythonCases() []pythonCase {
	return slices.Concat(pythonExitCases(), pythonQuietCases())
}

func pythonExitCases() []pythonCase {
	return []pythonCase{
		{
			name:   "return then call",
			source: "def run(total):\n    return total\n    audit(total)\n",
			wants:  []pythonWant{{line: 3, token: "return"}},
		},
		{
			name:   "raise then return",
			source: "def run(failure):\n    raise failure\n    return\n",
			wants:  []pythonWant{{line: 3, token: "raise"}},
		},
		{
			name: "continue then call",
			source: "def run(items):\n    for item in items:\n        continue\n" +
				"        print(item)\n",
			wants: []pythonWant{{line: 4, token: "continue"}},
		},
		{
			name:   "function definition does not hoist",
			source: "def run():\n    return 1\n    def late():\n        pass\n",
			wants:  []pythonWant{{line: 3, token: "return"}},
		},
		{
			name:   "inner function with yield warns",
			source: "def run():\n    return 1\n    def late():\n        yield 1\n",
			wants:  []pythonWant{{line: 3, token: "return"}},
		},
		{
			name:   "comment between return and call",
			source: "def run():\n    return 1\n    # note\n    log()\n",
			wants:  []pythonWant{{line: 4, token: "return"}},
		},
		{
			name:   "two statements report the first",
			source: "def run():\n    return 1\n    log(1)\n    log(2)\n",
			wants:  []pythonWant{{line: 3, token: "return"}},
		},
		{
			name: "two dead blocks",
			source: "def first():\n    return 1\n    log(1)\n" +
				"def second():\n    return 2\n    log(2)\n",
			wants: []pythonWant{{line: 3, token: "return"}, {line: 6, token: "return"}},
		},
	}
}

func pythonQuietCases() []pythonCase {
	return []pythonCase{
		{
			name:   "return then yield",
			source: "def run():\n    return\n    yield\n",
		},
		{
			name:   "raise then yield",
			source: "def run():\n    raise NotImplementedError\n    yield b\"\"\n",
		},
		{
			name:   "return then call then yield",
			source: "def run():\n    return\n    log()\n    yield\n",
		},
		{
			name:   "comment after return",
			source: "def run():\n    return 1\n    # note\n",
		},
		{
			name:   "return in if then call",
			source: "def run(on):\n    if on:\n        return 1\n    log()\n",
		},
	}
}

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	for _, testCase := range pythonCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"app/a.py": testCase.source})
			hits := NewAnalyzer().Analyze(ctx)
			want := make([]finding.Finding, 0, len(testCase.wants))
			for _, wantLine := range testCase.wants {
				want = append(want, deadFinding("app/a.py", wantLine.line, wantLine.token))
			}
			checkFindings(t, hits, want)
		})
	}
}
