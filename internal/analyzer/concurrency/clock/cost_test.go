package clock

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type costCase struct {
	name     string
	files    map[string]string
	want     []string
	contains []string
}

func costSpots(hits []finding.Finding) []string {
	spots := make([]string, 0, len(hits))
	for _, hit := range hits {
		spots = append(spots, fmt.Sprintf("%s:%d %s", hit.File, hit.Line, hit.Severity))
	}
	slices.Sort(spots)
	return spots
}

func costText(hits []finding.Finding) string {
	var text strings.Builder
	for _, hit := range hits {
		text.WriteString(hit.Message + " | " + hit.Suggestion + "\n")
	}
	return text.String()
}

func runCostCases(t *testing.T, testCases []costCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			hits := NewAnalyzer().Analyze(langfixture.Context(t, testCase.files))
			if got := costSpots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
			text := costText(hits)
			for _, part := range testCase.contains {
				if !strings.Contains(text, part) {
					t.Fatalf("output lacks %q:\n%s", part, text)
				}
			}
		})
	}
}

func TestWrapperCost(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "a wrapper weighs its call-site durations in the same file",
			files: map[string]string{
				"a.test.mjs": "export const pause = (ms) => new Promise((r) => setTimeout(r, ms));\n" +
					"test('a', async () => {\n  await pause(5500);\n  await pause(5500);\n});\n",
			},
			want:     []string{"a.test.mjs:1 warning"},
			contains: []string{"pause", "2 calls", "11.0 s"},
		},
		{
			name: "a wrapper is followed into the files that import it",
			files: map[string]string{
				"test/support.mjs": "export const pause = (ms) => new Promise((r) => setTimeout(r, ms));\n",
				"test/demo/a.test.mjs": "import { pause } from '../support.mjs';\n" +
					"test('a', async () => {\n  await pause(1000);\n  await pause(1000);\n  await pause(1000);\n});\n",
				"test/demo/b.test.mjs": "test('b', async () => {\n  await pause(9000);\n});\n",
			},
			want:     []string{"test/support.mjs:1 warning"},
			contains: []string{"3 calls", "3.0 s"},
		},
		{
			name: "a wrapper with a literal wait is weighed per call",
			files: map[string]string{
				"a.test.mjs": "const pause = () => new Promise((r) => setTimeout(r, 300));\n" +
					"test('a', async () => {\n  await pause();\n  await pause();\n  await pause();\n  await pause();\n});\n",
			},
			want:     []string{"a.test.mjs:1 warning"},
			contains: []string{"4 calls", "1.2 s"},
		},
		{
			name: "a python wrapper takes seconds from its caller",
			files: map[string]string{
				"app/wait.py": "import time\n\ndef nap(secs):\n    time.sleep(secs)\n\n" +
					"def run():\n    nap(3)\n    nap(2)\n",
			},
			want:     []string{"app/wait.py:4 warning"},
			contains: []string{"nap", "2 calls", "5.0 s"},
		},
		{
			name: "a wrapper call weighs the constant it passes",
			files: map[string]string{"a.test.mjs": "const PAUSE_MS = 5500;\n" +
				"const pause = (ms) => new Promise((r) => setTimeout(r, ms));\n" +
				"test('a', async () => {\n  await pause(PAUSE_MS);\n  await pause(PAUSE_MS);\n});\n"},
			want:     []string{"a.test.mjs:2 warning"},
			contains: []string{"2 calls", "11.0 s"},
		},
		{
			name: "an exported constant is resolved across files",
			files: map[string]string{
				"test/support.mjs": "export const GRACE_MS = 4000;\n" +
					"export const pause = (ms) => new Promise((r) => setTimeout(r, ms));\n",
				"test/a.test.mjs": "import { GRACE_MS, pause } from './support.mjs';\n" +
					"test('a', async () => {\n  await pause(GRACE_MS);\n});\n",
			},
			want:     []string{"test/support.mjs:2 warning"},
			contains: []string{"1 call,", "4.0 s"},
		},
		{
			name: "a python wrapper call weighs the constant it passes",
			files: map[string]string{"app/wait.py": "import time\nWAIT = 2\n\ndef nap(secs):\n" +
				"    time.sleep(secs)\n\ndef run():\n    nap(WAIT)\n    nap(WAIT)\n"},
			want:     []string{"app/wait.py:5 warning"},
			contains: []string{"2 calls", "4.0 s"},
		},
		{
			name: "a wrapper called under fake timers costs nothing",
			files: map[string]string{
				"a.test.mjs": "const pause = (ms) => new Promise((r) => setTimeout(r, ms));\n" +
					"vi.useFakeTimers();\ntest('a', async () => {\n  await pause(5500);\n});\n",
			},
		},
	}
	runCostCases(t, testCases)
}

func TestRankedSeverity(t *testing.T) {
	t.Parallel()

	var many strings.Builder
	for step := 1; step <= 12; step++ {
		fmt.Fprintf(&many, "  await sleep(%d);\n", step*1000)
	}
	testCases := []costCase{
		{
			name: "only the costliest ten sites warn",
			files: map[string]string{
				"a.test.ts": "test('a', async () => {\n" + many.String() + "});\n",
			},
			want: []string{
				"a.test.ts:10 warning", "a.test.ts:11 warning", "a.test.ts:12 warning",
				"a.test.ts:13 warning", "a.test.ts:2 info", "a.test.ts:3 info",
				"a.test.ts:4 warning", "a.test.ts:5 warning", "a.test.ts:6 warning",
				"a.test.ts:7 warning", "a.test.ts:8 warning", "a.test.ts:9 warning",
			},
			contains: []string{"12.0 s"},
		},
		{
			name: "a cheap wait never warns",
			files: map[string]string{
				"a.test.ts": "test('a', async () => {\n  await sleep(50);\n});\n",
			},
			want:     []string{"a.test.ts:2 info"},
			contains: []string{"50 ms"},
		},
	}
	runCostCases(t, testCases)
}

func TestBrowserAdvice(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "a puppeteer suite is advised on the page clock",
			files: map[string]string{"a.test.mjs": "import puppeteer from 'puppeteer';\n" +
				"test('a', async () => {\n  await new Promise((r) => setTimeout(r, 2000));\n});\n"},
			want:     []string{"a.test.mjs:3 warning"},
			contains: []string{"page clock", "setVirtualTimePolicy"},
		},
		{
			name: "a playwright suite is advised on the page clock",
			files: map[string]string{"a.test.ts": "import { chromium } from 'playwright';\n" +
				"test('a', async () => {\n  await sleep(2000);\n});\n"},
			want:     []string{"a.test.ts:3 warning"},
			contains: []string{"page.clock"},
		},
		{
			name: "a unit suite keeps the fake-timer advice",
			files: map[string]string{
				"a.test.ts": "test('a', async () => {\n  await sleep(2000);\n});\n",
			},
			want:     []string{"a.test.ts:2 warning"},
			contains: []string{"vi.useFakeTimers"},
		},
	}
	runCostCases(t, testCases)
}

func TestGoAndDartWrapperCost(t *testing.T) {
	t.Parallel()

	t.Run("go sleep wrapper", func(t *testing.T) {
		t.Parallel()
		hits := analyzeSource(t, "package foo\nimport \"time\"\n"+
			"func nap(d time.Duration) { time.Sleep(d) }\n"+
			"func f() {\n\tnap(5 * time.Second)\n\tnap(5 * time.Second)\n}\n")
		if got, want := costSpots(hits), []string{"foo.go:3 warning"}; !slices.Equal(got, want) {
			t.Fatalf("findings = %v, want %v", got, want)
		}
		if text := costText(hits); !strings.Contains(text, "2 calls") ||
			!strings.Contains(text, "10.0 s") {
			t.Fatalf("message lacks the cost: %s", text)
		}
	})
	t.Run("dart wait wrapper", func(t *testing.T) {
		t.Parallel()
		ctx := dartfixture.Context(t, map[string]string{
			"test/a_test.dart": "Future<void> pause(int ms) => " +
				"Future<void>.delayed(Duration(milliseconds: ms));\n" +
				"void f() async { await pause(5500); await pause(5500); }\n",
		})
		hits := NewAnalyzer().Analyze(ctx)
		if got, want := costSpots(
			hits,
		), []string{
			"test/a_test.dart:1 warning",
		}; !slices.Equal(
			got,
			want,
		) {
			t.Fatalf("findings = %v, want %v", got, want)
		}
		if text := costText(hits); !strings.Contains(text, "2 calls") ||
			!strings.Contains(text, "11.0 s") {
			t.Fatalf("message lacks the cost: %s", text)
		}
	})
}
