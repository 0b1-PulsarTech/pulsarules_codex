package subscription

import (
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
)

type languageCase struct {
	name   string
	path   string
	source string
	want   []int
}

func pythonCases() []languageCase {
	return []languageCase{
		{
			name: "python handle never released", path: "app.py",
			source: "def run(bus, cb):\n    sub = bus.subscribe(cb)\n    sub.poll()\n",
			want:   []int{2},
		},
		{
			name: "python cancel pair never called", path: "app.py",
			source: "def run(bus):\n    events, cancel = bus.subscribe('t')\n    events.poll()\n",
			want:   []int{2},
		},
		{
			name: "python released returned stored or entered", path: "app.py",
			source: "def a(bus, cb):\n    sub = bus.subscribe(cb)\n    try:\n        sub.poll()\n" +
				"    finally:\n        sub.unsubscribe()\n" +
				"def b(bus, cb):\n    sub = bus.subscribe(cb)\n    bus.unsubscribe(sub)\n" +
				"def c(bus, cb):\n    sub = bus.subscribe(cb)\n    return sub\n" +
				"def d(self, bus, cb):\n    sub = bus.subscribe(cb)\n    self.sub = sub\n" +
				"def e(bus, cb):\n    with bus.subscribe(cb) as sub:\n        sub.poll()\n" +
				"def f(bus, stack):\n    sub = bus.subscribe(None)\n    stack.callback(sub.unsubscribe)\n" +
				"def g(bus):\n    events, cancel = bus.subscribe('t')\n    cancel()\n",
		},
	}
}

func typescriptCases() []languageCase {
	return []languageCase{
		{
			name:   "typescript handle never released",
			path:   "app.ts",
			source: "function run(bus: Bus, cb: Cb) {\n  const sub = bus.subscribe(cb);\n  sub.poll();\n}\n",
			want:   []int{2},
		},
		{
			name:   "typescript destructured pair never called",
			path:   "app.ts",
			source: "function run(bus: Bus) {\n  const [events, cancel] = bus.subscribe('t');\n  events.poll();\n}\n",
			want:   []int{2},
		},
		{
			name: "typescript released returned stored or handed over",
			path: "app.ts",
			source: "function a(bus: Bus, cb: Cb) {\n  const sub = bus.subscribe(cb);\n  sub.unsubscribe();\n}\n" +
				"function b(store: Store, cb: Cb) {\n  const unsub = store.subscribe(cb);\n  unsub();\n}\n" +
				"function c(store: Store, cb: Cb) {\n  const unsub = store.subscribe(cb);\n  return unsub;\n}\n" +
				"function d(store: Store, cb: Cb) {\n  const unsub = store.subscribe(cb);\n  onDestroy(unsub);\n}\n" +
				"function e(this: Holder, bus: Bus, cb: Cb) {\n  const sub = bus.subscribe(cb);\n  this.sub = sub;\n}\n" +
				"function f(bus: Bus, cb: Cb) {\n  const sub = bus.subscribe(cb);\n  return () => sub.unsubscribe();\n}\n" +
				"function g(bus: Bus) {\n  const [events, cancel] = bus.subscribe('t');\n  cancel();\n}\n",
		},
	}
}

func dartCases() []languageCase {
	return []languageCase{
		{
			name:   "dart subscription never cancelled",
			path:   "lib/app.dart",
			source: "void run(Stream<int> events) {\n  final sub = events.listen((event) {});\n  sub.pause();\n}\n",
			want:   []int{2},
		},
		{
			name: "dart cancelled stored or handed over",
			path: "lib/app.dart",
			source: "Future<void> a(Stream<int> events) async {\n  final sub = events.listen((event) {});\n  await sub.cancel();\n}\n" +
				"void b(Stream<int> events, List<Object> subs) {\n  final sub = events.listen((event) {});\n  subs.add(sub);\n}\n" +
				"void c(Stream<int> events) {\n  final sub = events.listen((event) {});\n  addTearDown(sub.cancel);\n}\n" +
				"StreamSubscription<int> d(Stream<int> events) {\n  final sub = events.listen((event) {});\n  return sub;\n}\n" +
				"class E {\n  StreamSubscription<int>? field;\n  void run(Stream<int> events) {\n    field = events.listen((event) {});\n  }\n}\n",
		},
	}
}

func TestAnalyzeOtherLanguages(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(pythonCases(), typescriptCases(), dartCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if filepath.Ext(testCase.path) == ".dart" {
				if _, err := exec.LookPath("dart"); err != nil {
					t.Skip("dart is not installed")
				}
			}
			hits := NewAnalyzer().Analyze(languageContext(t, testCase))
			lines := make([]int, 0, len(hits))
			for _, hit := range hits {
				lines = append(lines, hit.Line)
			}
			if !slices.Equal(lines, testCase.want) {
				t.Fatalf("lines got %v, want %v", lines, testCase.want)
			}
		})
	}
}

func languageContext(t *testing.T, testCase languageCase) *pass.Context {
	t.Helper()

	content := []byte(testCase.source)
	cache := syntax.NewCache(
		[]syntax.Provider{tssyntax.New(), treesyntax.New(), dartsyntax.New()},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: testCase.path, Content: content}},
			Read:    func(string) ([]byte, bool) { return content, true },
			Module:  func() string { return "" },
		},
	)
	return &pass.Context{
		Syntax: cache,
		ChangedFiles: []pass.FileChange{
			{Path: testCase.path, Extension: filepath.Ext(testCase.path)},
		},
	}
}
