package clock

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestControlledClockScript(t *testing.T) {
	t.Parallel()

	const (
		vitestWait  = "test('a', async () => {\n  await sleep(2000);\n});\n"
		pausedWrite = "export const pause = (ms) => new Promise((r) => setTimeout(r, ms));\n"
	)
	testCases := []costCase{
		{
			name:  "a vitest file with fake timers waits on no real clock",
			files: map[string]string{"a.test.ts": "vi.useFakeTimers();\n" + vitestWait},
		},
		{
			name:  "a jest file with fake timers waits on no real clock",
			files: map[string]string{"a.test.ts": "jest.useFakeTimers();\n" + vitestWait},
		},
		{
			name: "a sinon file with fake timers waits on no real clock",
			files: map[string]string{
				"a.test.ts": "const clock = sinon.useFakeTimers();\n" + vitestWait,
			},
		},
		{
			name: "a playwright file with an installed page clock waits on no real clock",
			files: map[string]string{
				"a.test.ts": "test('a', async ({ page }) => {\n  await page.clock.install();\n" +
					"  await sleep(2000);\n});\n",
			},
		},
		{
			name:  "a file with an unrelated install call still waits for real",
			files: map[string]string{"a.test.ts": "npm.install();\n" + vitestWait},
			want:  []string{"a.test.ts:3 warning"},
		},
		{
			name: "a wrapper defined in a controlled file is exempt",
			files: map[string]string{
				"a.test.mjs": "vi.useFakeTimers();\n" + pausedWrite +
					"test('a', async () => {\n  await pause(5500);\n});\n",
			},
		},
		{
			name: "a wrapper counts only the calls from uncontrolled files",
			files: map[string]string{
				"test/support.mjs": pausedWrite,
				"test/a.test.mjs": "import { pause } from './support.mjs';\nvi.useFakeTimers();\n" +
					"test('a', async () => {\n  await pause(9000);\n});\n",
				"test/b.test.mjs": "import { pause } from './support.mjs';\n" +
					"test('b', async () => {\n  await pause(2000);\n});\n",
			},
			want:     []string{"test/support.mjs:1 warning"},
			contains: []string{"1 call,", "2.0 s"},
		},
	}
	runCostCases(t, testCases)
}

func TestControlledClockPython(t *testing.T) {
	t.Parallel()

	const wait = "\n\ndef test_a():\n    time.sleep(2)\n"
	testCases := []costCase{
		{
			name: "a freezegun file waits on no real clock",
			files: map[string]string{
				"app/a_test.py": "import time\nfrom freezegun import freeze_time" + wait,
			},
		},
		{
			name:  "a time_machine file waits on no real clock",
			files: map[string]string{"app/a_test.py": "import time\nimport time_machine" + wait},
		},
		{
			name:  "a looptime file waits on no real clock",
			files: map[string]string{"app/a_test.py": "import time\nimport looptime" + wait},
		},
		{
			name:  "a plain file still waits for real",
			files: map[string]string{"app/a_test.py": "import time\nimport pytest" + wait},
			want:  []string{"app/a_test.py:5 warning"},
		},
	}
	runCostCases(t, testCases)
}

func TestControlledClockGo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name: "a synctest file with a huge sleep waits on the fake clock",
			source: "package foo\nimport (\n\t\"testing\"\n\t\"testing/synctest\"\n\t\"time\"\n)\n" +
				"func TestX(t *testing.T) {\n\ttime.Sleep(1000 * time.Hour)\n\tsynctest.Wait()\n}\n",
		},
		{
			name:   "a file without synctest still waits for real",
			source: "package foo\nimport \"time\"\nfunc f() { time.Sleep(time.Second) }\n",
			want:   []string{"foo.go:3 warning"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := costSpots(
				analyzeSource(t, testCase.source),
			); !slices.Equal(
				got,
				testCase.want,
			) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestControlledClockDart(t *testing.T) {
	t.Parallel()

	const wait = "Future<void> f() async {\n  await Future<void>.delayed(const Duration(seconds: 2));\n}\n"
	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "a fakeAsync file waits on no real clock",
			source: "void main() {\n  fakeAsync((async) {});\n}\n" + wait,
		},
		{
			name:   "a FakeAsync file waits on no real clock",
			source: "void main() {\n  final async = FakeAsync();\n}\n" + wait,
		},
		{
			name:   "a withClock file waits on no real clock",
			source: "void main() {\n  withClock(Clock.fixed(DateTime(2026)), () {});\n}\n" + wait,
		},
		{
			name:   "a plain file still waits for real",
			source: "void main() {}\n" + wait,
			want:   []string{"test/a_test.dart:3 warning"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := dartfixture.Context(t, map[string]string{"test/a_test.dart": testCase.source})
			if got := costSpots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
