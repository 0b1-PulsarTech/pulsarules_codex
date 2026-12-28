package portlock

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	const goHead = "package a\n\nfunc (pool *Pool) run() {\n"
	testCases := []struct {
		name, path, content string
		want                []string
	}{
		{
			name: "switch that releases in every clause",
			path: "a.go",
			content: goHead + "\tpool.mu.Lock()\n\tswitch pool.mode {\n\tcase 1:\n" +
				"\t\tpool.mu.Unlock()\n\tdefault:\n\t\tpool.mu.Unlock()\n\t}\n" +
				"\tpool.monitor.Succeeded(event)\n}\n",
		},
		{
			name: "deferred unlock",
			path: "a.go",
			content: goHead + "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n" +
				"\tpool.monitor.Succeeded(event)\n}\n",
			want: []string{"a.go:6"},
		},
		{
			name: "between lock and unlock",
			path: "a.go",
			content: goHead + "\tpool.mu.RLock()\n\tpool.metrics.hits.Inc()\n" +
				"\tpool.mu.RUnlock()\n\tpool.monitor.Succeeded(event)\n}\n",
			want: []string{"a.go:5"},
		},
		{
			name: "branch that unlocks and leaves",
			path: "a.go",
			content: goHead + "\tpool.mu.Lock()\n\tif pool.closed {\n\t\tpool.mu.Unlock()\n" +
				"\t\tpool.monitor.Failed(event)\n\t\treturn\n\t}\n" +
				"\tpool.monitor.Started(event)\n\tpool.mu.Unlock()\n}\n",
			want: []string{"a.go:10"},
		},
		{
			name:    "call after the unlock",
			path:    "a.go",
			content: goHead + "\tpool.mu.Unlock()\n\tpool.monitor.Succeeded(event)\n}\n",
		},
		{
			name: "goroutine and stored closure",
			path: "a.go",
			content: goHead + "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n" +
				"\tgo pool.monitor.Succeeded(event)\n" +
				"\tpool.later = func() { pool.monitor.Failed(event) }\n}\n",
		},
		{
			name: "another lock released",
			path: "a.go",
			content: goHead + "\tpool.first.Lock()\n\tpool.second.Lock()\n\tpool.first.Unlock()\n" +
				"\tpool.monitor.Succeeded(event)\n\tpool.second.Unlock()\n}\n",
			want: []string{"a.go:7"},
		},
		{
			name: "other names and reads",
			path: "a.go",
			content: "package a\n\nimport \"runtime/metrics\"\n\n" +
				goHead[len("package a\n\n"):] +
				"\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n\tmetrics.RecordAll(sample)\n" +
				"\tpool.recorder.Record(row)\n\tpool.monitor.Scale()\n\tpool.stats.Add(1)\n}\n",
		},
		{
			name: "reporter and non-event method",
			path: "a.go",
			content: goHead + "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n" +
				"\tpool.reporter.Record(row)\n\tpool.monitor.Scale()\n}\n",
		},
		{
			name: "singular metric port",
			path: "a.go",
			content: goHead + "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n" +
				"\tpool.metric.Started(event)\n}\n",
			want: []string{"a.go:6"},
		},
		{
			name: "test support is skipped",
			path: "testutil/a.go",
			content: goHead + "\tpool.mu.Lock()\n\tdefer pool.mu.Unlock()\n" +
				"\tpool.monitor.Succeeded(event)\n}\n",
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
