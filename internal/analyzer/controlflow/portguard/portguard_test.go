package portguard

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		content string
		want    []string
	}{
		{
			"go", "a.go",
			"package a\n\nfunc (client Client) run() {\n" +
				"\tif client.monitor != nil {\n\t\tclient.monitor.Succeeded(event)\n\t}\n" +
				"\tif client.queryTracer != nil {\n\t\tclient.queryTracer.Start(ctx)\n\t}\n" +
				"\tif client.cache != nil {\n\t\tclient.cache.Put(key)\n\t}\n" +
				"\tif client.monitor != nil {\n\t\tclient.monitor.Close()\n\t}\n}\n",
			[]string{"a.go:4", "a.go:7"},
		},
		{
			"go option that ignores nil",
			"a.go",
			"package a\n\nfunc WithMonitor(monitor Monitor) Option {\n\treturn func(client *Client) {\n" +
				"\t\tif monitor != nil {\n\t\t\tclient.monitor = monitor\n\t\t}\n\t}\n}\n",
			nil,
		},
		{
			"python",
			"a.py",
			"def run(self):\n    if self.monitor is not None:\n        self.monitor.succeeded(event)\n" +
				"    if self.metrics:\n        self.metrics.count(1)\n" +
				"    if self.cache:\n        self.cache.put(key)\n",
			[]string{"a.py:2", "a.py:4"},
		},
		{
			"typescript", "a.ts",
			"this.monitor?.succeeded(event);\n" +
				"if (this.tracer) { this.tracer.start(); }\n" +
				"const observer = new ResizeObserver(run);\nobserver?.observe(node);\n" +
				"observer?.disconnect();\nthis.cache?.put(key);\n",
			[]string{"a.ts:1", "a.ts:2"},
		},
		{
			"data under a port name", "a.ts",
			"data.metrics?.map(render);\nif (metrics) metrics.join();\nmetrics?.count(1);\n",
			[]string{"a.ts:3"},
		},
		{
			"media recorder", "a.ts",
			"recorder?.stop();\nrecorder?.discard();\nmonitor?.succeeded(event);\n",
			[]string{"a.ts:3"},
		},
		{
			"go recorder that owns state", "a.go",
			"package a\n\nfunc (reporter Reporter) run() error {\n" +
				"\tif reporter.recorder != nil {\n\t\treturn reporter.recorder.Record(state)\n\t}\n" +
				"\treturn nil\n}\n",
			nil,
		},
		{
			"test file",
			"a_test.go",
			"package a\n\nfunc run() {\n\tif monitor != nil {\n\t\tmonitor.Failed(e)\n\t}\n}\n",
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = `void run() {
  monitor?.succeeded(event);
  if (_tracer != null) { _tracer.start(); }
  _monitor?.dispose();
  cache?.put(key);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	want := []string{"lib/a.dart:2", "lib/a.dart:3"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_ConfiguredPorts(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"a.ts": "this.monitor?.succeeded(event);\nthis.auditSink?.write(event);\n",
	})
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: map[string]any{"ports": []string{"sink"}}},
	}}
	want := []string{"a.ts:2"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}
