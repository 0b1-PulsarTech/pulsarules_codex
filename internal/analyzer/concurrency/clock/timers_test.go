package clock

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestGoProductionTimers(t *testing.T) {
	t.Parallel()

	const head = "package foo\nimport \"time\"\n"
	testCases := []struct {
		name     string
		source   string
		want     []string
		contains []string
	}{
		{
			name:     "a ticker with a literal period",
			source:   head + "func f() {\n\ttime.NewTicker(5 * time.Second)\n}\n",
			want:     []string{"foo.go:4 info"},
			contains: []string{"time.NewTicker", "5.0 s", "dependency"},
		},
		{
			name: "a ticker with an aliased const period",
			source: head + "const window = time.Minute\nconst every = window\n" +
				"func f() {\n\ttime.NewTicker(every)\n}\n",
			want:     []string{"foo.go:6 info"},
			contains: []string{"60.0 s"},
		},
		{
			name:   "a one-shot timer under five seconds is left alone",
			source: head + "func f() {\n\ttime.NewTimer(2 * time.Second)\n}\n",
		},
		{
			name: "a ticker with a const period",
			source: head + "const every = 2 * time.Minute\n" +
				"func f() {\n\ttime.NewTicker(every)\n}\n",
			want:     []string{"foo.go:5 info"},
			contains: []string{"120.0 s"},
		},
		{
			name:   "tick, after func and timer",
			source: head + "func f() {\n\ttime.Tick(time.Minute)\n\ttime.AfterFunc(30 * time.Second, f)\n\ttime.NewTimer(time.Hour)\n}\n",
			want:   []string{"foo.go:4 info", "foo.go:5 info", "foo.go:6 info"},
		},
		{
			name:   "a period taken from a parameter is injected",
			source: head + "func f(every time.Duration) {\n\ttime.NewTicker(every)\n}\n",
		},
		{
			name:   "a period read from a field is injected",
			source: head + "func (svc *Svc) f() {\n\ttime.NewTicker(svc.every)\n}\n",
		},
		{
			name:   "a period under one second is left alone",
			source: head + "func f() {\n\ttime.NewTicker(500 * time.Millisecond)\n}\n",
		},
		{
			name: "the main package is the composition root",
			source: "package main\nimport \"time\"\n" +
				"func run() {\n\ttime.NewTicker(time.Minute)\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			hits := analyzeSource(t, testCase.source)
			if got := costSpots(hits); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
			for _, part := range testCase.contains {
				if text := costText(hits); !strings.Contains(text, part) {
					t.Fatalf("output lacks %q:\n%s", part, text)
				}
			}
		})
	}
}

func TestScriptProductionTimers(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "setInterval with a literal period",
			files: map[string]string{
				"src/a.ts": "export function start(poll: () => void) {\n  setInterval(poll, 60_000);\n}\n",
			},
			want:     []string{"src/a.ts:2 info"},
			contains: []string{"setInterval", "60.0 s", "scheduler as a dependency"},
		},
		{
			name: "setTimeout with a const period",
			files: map[string]string{
				"src/a.ts": "const GRACE_MS = 8500;\nexport function f(cb: () => void) {\n" +
					"  setTimeout(cb, GRACE_MS);\n}\n",
			},
			want:     []string{"src/a.ts:3 info"},
			contains: []string{"setTimeout", "8.5 s"},
		},
		{
			name: "a one-shot delay under five seconds is left alone",
			files: map[string]string{
				"src/a.ts": "export function f(cb: () => void) {\n  setTimeout(cb, 2000);\n}\n",
			},
		},
		{
			name: "a period taken from a parameter is injected",
			files: map[string]string{
				"src/a.ts": "export function f(cb: () => void, every: number) {\n  setInterval(cb, every);\n}\n",
			},
		},
		{
			name: "a period read from config is injected",
			files: map[string]string{
				"src/a.ts": "export function f(cb: () => void) {\n  setInterval(cb, cfg.every);\n}\n",
			},
		},
		{
			name: "a short period is left alone",
			files: map[string]string{
				"src/a.ts": "export function f(cb: () => void) {\n  setInterval(cb, 200);\n}\n",
			},
		},
		{
			name: "a test file is not production",
			files: map[string]string{
				"src/a.test.ts": "test('a', () => {\n  setInterval(tick, 60000);\n});\n",
			},
		},
		{
			name: "a main module is the composition root",
			files: map[string]string{
				"src/main.ts": "setInterval(poll, 60000);\n",
			},
		},
	}
	runCostCases(t, testCases)
}

func TestPythonProductionTimers(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "call_later with a literal delay",
			files: map[string]string{
				"app/a.py": "def start(loop, cb):\n    loop.call_later(30, cb)\n",
			},
			want:     []string{"app/a.py:2 info"},
			contains: []string{"call_later", "30.0 s"},
		},
		{
			name: "threading.Timer with a literal delay",
			files: map[string]string{
				"app/a.py": "import threading\n\ndef start(cb):\n    threading.Timer(60.0, cb).start()\n",
			},
			want:     []string{"app/a.py:4 info"},
			contains: []string{"threading.Timer", "60.0 s"},
		},
		{
			name: "a delay taken from a parameter is injected",
			files: map[string]string{
				"app/a.py": "def start(loop, cb, delay):\n    loop.call_later(delay, cb)\n",
			},
		},
		{
			name: "a __main__ module is the composition root",
			files: map[string]string{
				"app/__main__.py": "def start(loop, cb):\n    loop.call_later(30, cb)\n",
			},
		},
	}
	runCostCases(t, testCases)
}

func TestDartProductionTimers(t *testing.T) {
	t.Parallel()

	testCases := []costCase{
		{
			name: "Timer.periodic and Timer with literal durations",
			files: map[string]string{
				"lib/a.dart": "import 'dart:async';\nvoid f(void Function(Timer) cb) {\n" +
					"  Timer.periodic(const Duration(seconds: 60), cb);\n" +
					"  Timer(Duration(seconds: 5), () {});\n}\n",
			},
			want:     []string{"lib/a.dart:3 info", "lib/a.dart:4 info"},
			contains: []string{"Timer.periodic", "60.0 s"},
		},
		{
			name: "a duration taken from a parameter is injected",
			files: map[string]string{
				"lib/a.dart": "import 'dart:async';\nvoid f(Duration every) {\n" +
					"  Timer.periodic(every, (_) {});\n}\n",
			},
		},
		{
			name: "a main.dart is the composition root",
			files: map[string]string{
				"lib/main.dart": "import 'dart:async';\nvoid f() {\n" +
					"  Timer.periodic(const Duration(seconds: 60), (_) {});\n}\n",
			},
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
				if text := costText(hits); !strings.Contains(text, part) {
					t.Fatalf("output lacks %q:\n%s", part, text)
				}
			}
		})
	}
}
