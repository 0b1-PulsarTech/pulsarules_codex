package clock

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAliasAndExportCost(t *testing.T) {
	t.Parallel()

	runCostCases(t, []costCase{
		{
			name: "a typescript alias follows to its literal",
			files: map[string]string{
				"src/a.test.ts": "const A = 2000;\nconst B = A;\n" +
					"test('waits', async () => {\n  await sleep(B);\n});\n",
			},
			want:     []string{"src/a.test.ts:4 error"},
			contains: []string{"2.0 s"},
		},
		{
			name: "a python name outside __all__ is not shared",
			files: map[string]string{
				"app/a.py": "__all__ = ['OTHER']\nWAIT = 2\nOTHER = 3\n",
				"app/b.py": "import time\nfrom a import WAIT\n\ndef run():\n    time.sleep(WAIT)\n",
			},
			want: []string{"app/b.py:5 warning"},
		},
		{
			name: "a python name inside __all__ is shared",
			files: map[string]string{
				"app/a.py": "__all__ = ['WAIT']\nWAIT = 2\n",
				"app/b.py": "import time\nfrom a import WAIT\n\ndef run():\n    time.sleep(WAIT)\n",
			},
			want:     []string{"app/b.py:5 error"},
			contains: []string{"2.0 s"},
		},
		{
			name: "a python alias follows to its literal",
			files: map[string]string{
				"app/a.py": "BASE = 2\nWAIT = BASE\n\ndef run():\n    import time\n    time.sleep(WAIT)\n",
			},
			want:     []string{"app/a.py:6 error"},
			contains: []string{"2.0 s"},
		},
	})
}

func TestDartAliasAndUnitCost(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "a dart alias follows to its duration",
			files: map[string]string{
				"lib/a.dart": "const _a = Duration(seconds: 4);\nconst _b = _a;\n" +
					"Future<void> f() async {\n  await Future<void>.delayed(_b);\n}\n",
			},
			want:     []string{"lib/a.dart:4 error"},
			contains: []string{"4.0 s"},
		},
		{
			name: "a dart wrapper takes the unit of its duration parameter",
			files: map[string]string{
				"lib/a.dart": "Future<void> pause(int n) => Future<void>.delayed(Duration(seconds: n));\n" +
					"void f() async { await pause(3); await pause(2); }\n",
			},
			want:     []string{"lib/a.dart:1 error"},
			contains: []string{"2 calls", "5.0 s"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			hits := NewAnalyzer().Analyze(dartfixture.Context(t, testCase.files))
			if got := costSpots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
			for _, part := range testCase.contains {
				if !strings.Contains(costText(hits), part) {
					t.Fatalf("output lacks %q:\n%s", part, costText(hits))
				}
			}
		})
	}
}
