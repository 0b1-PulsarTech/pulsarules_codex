package nilguards

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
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
			text: "class Service {\n" +
				"  run() {\n" +
				"    if (this.monitor) this.monitor.failed();\n" +
				"    if (this.monitor !== undefined && ready) { this.monitor.done(); }\n" +
				"    this.monitor?.started();\n" +
				"    monitor && monitor.done();\n" +
				"  }\n" +
				"}\n",
			want: []syntax.NilGuard{
				{Line: 3, Operand: "this.monitor", Method: "failed"},
				{Line: 4, Operand: "this.monitor", Method: "done"},
				{Line: 5, Operand: "this.monitor", Method: "started"},
				{Line: 6, Operand: "monitor", Method: "done"},
			},
		},
		{
			name: "an early return, the other branch and a ternary",
			text: "function run() {\n" +
				"  if (!this.monitor) return;\n" +
				"  if (null == tracer || off) { return; }\n" +
				"  if (metrics === undefined) { skip(); } else { metrics.hit(); }\n" +
				"  monitor ? monitor.done() : undefined;\n" +
				"  tracer.start();\n" +
				"  this.monitor.done();\n" +
				"}\n",
			want: []syntax.NilGuard{
				{Line: 2, Operand: "this.monitor", Method: "done"},
				{Line: 3, Operand: "tracer", Method: "start"},
				{Line: 4, Operand: "metrics", Method: "hit"},
				{Line: 5, Operand: "monitor", Method: "done"},
			},
		},
		{
			name: "a return with a value and a condition that does not parse",
			text: "function run() {\n" +
				"  if (!monitor) return fail();\n" +
				"  monitor.done();\n" +
				"  if (ready && ) {}\n" +
				"}\n",
		},
		{
			name: "an assignment, a default and another receiver",
			text: "function run() {\n" +
				"  if (monitor) this.monitor = monitor;\n" +
				"  if (!monitor) monitor.done();\n" +
				"  if (monitor === undefined) monitor = discard;\n" +
				"  if (error) this.monitor.failed();\n" +
				"  this.monitor.done();\n" +
				"}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Collect(tsparse.Parse(testCase.text, core.ScriptKindTS), testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("nilguards = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
