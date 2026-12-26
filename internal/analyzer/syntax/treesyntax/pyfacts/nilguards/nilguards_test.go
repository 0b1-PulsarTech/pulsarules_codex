package nilguards

import (
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.NilGuard
	}{
		{
			name: "a call guarded by the presence of its receiver",
			text: "def f(self):\n" +
				"    if self.monitor:\n" +
				"        self.monitor.failed()\n" +
				"    if self.monitor is not None:\n" +
				"        self.monitor.done()\n" +
				"    if ready and monitor != None:\n" +
				"        monitor.done()\n",
			want: []syntax.NilGuard{
				{Line: 2, Operand: "self.monitor", Method: "failed"},
				{Line: 4, Operand: "self.monitor", Method: "done"},
				{Line: 6, Operand: "monitor", Method: "done"},
			},
		},
		{
			name: "an early return, the other branch, a ternary and a short circuit",
			text: "def f(self):\n" +
				"    if self.monitor is None:\n" +
				"        return\n" +
				"    if not tracer or off:\n" +
				"        return None\n" +
				"    if metrics is None:\n" +
				"        skip()\n" +
				"    else:\n" +
				"        metrics.hit()\n" +
				"    probe.done() if probe else None\n" +
				"    observer and observer.seen()\n" +
				"    tracer.start()\n" +
				"    self.monitor.done()\n",
			want: []syntax.NilGuard{
				{Line: 2, Operand: "self.monitor", Method: "done"},
				{Line: 4, Operand: "tracer", Method: "start"},
				{Line: 6, Operand: "metrics", Method: "hit"},
				{Line: 10, Operand: "probe", Method: "done"},
				{Line: 11, Operand: "observer", Method: "seen"},
			},
		},
		{
			name: "a return with a value",
			text: "def f(self):\n" +
				"    if monitor is None:\n" +
				"        return None, missing\n" +
				"    monitor.done()\n",
		},
		{
			name: "an assignment, a default and another receiver",
			text: "def f(self):\n" +
				"    if monitor is None:\n" +
				"        monitor = Discard()\n" +
				"    if monitor is not None:\n" +
				"        self.monitor = monitor\n" +
				"    if error:\n" +
				"        self.monitor.failed()\n" +
				"    if not monitor:\n" +
				"        monitor.done()\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			lang := python.Language()
			source := []byte(testCase.text)
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Collect(tree.RootNode(), lang, source)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("nilguards = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
