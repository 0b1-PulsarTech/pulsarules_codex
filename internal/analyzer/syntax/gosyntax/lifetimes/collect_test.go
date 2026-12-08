package lifetimes

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, body string) []syntax.Lifetime {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse(
		"pkg.go",
		[]byte("package p\n\nimport (\n\t\"context\"\n\t\"time\"\n)\n\n"+body),
	)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file)
}

func ticker(line int, bounded bool) syntax.Lifetime {
	return syntax.Lifetime{Line: line, Kind: syntax.LifetimeTickerLoop, Bounded: bounded}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Lifetime
	}{
		{
			name: "ticker loop with no way out",
			body: "func run(tick *time.Ticker) {\n\tfor {\n\t\t<-tick.C\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(9, false)},
		},
		{
			name: "done arm bounds the loop",
			body: "func run(ctx context.Context, tick *time.Ticker) {\n\tfor {\n" +
				"\t\tselect {\n\t\tcase <-ctx.Done():\n\t\t\treturn\n\t\tcase <-tick.C:\n\t\t}\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(9, true)},
		},
		{
			name: "range over time.Tick",
			body: "func run(period time.Duration) {\n\tfor range time.Tick(period) {\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(9, false)},
		},
		{
			name: "hoisted ticker identifier",
			body: "func run(period time.Duration) {\n\ttick := time.NewTicker(period)\n" +
				"\tfor range tick.C {\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(10, false)},
		},
		{
			name: "struct field ticker",
			body: "type W struct{ tick *time.Ticker }\n\nfunc (w *W) run() {\n\tfor {\n" +
				"\t\t<-w.tick.C\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(11, false)},
		},
		{
			name: "break inside a nested switch does not exit",
			body: "func run(tick *time.Ticker) {\n\tfor {\n\t\t<-tick.C\n\t\tswitch {\n" +
				"\t\tdefault:\n\t\t\tbreak\n\t\t}\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(9, false)},
		},
		{
			name: "plain break exits the loop",
			body: "func run(tick *time.Ticker) {\n\tfor {\n\t\t<-tick.C\n\t\tbreak\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(9, true)},
		},
		{
			name: "labeled break exits through a nested select",
			body: "func run(tick *time.Ticker) {\nloop:\n\tfor {\n\t\tselect {\n" +
				"\t\tcase <-tick.C:\n\t\t\tbreak loop\n\t\t}\n\t}\n}\n",
			want: []syntax.Lifetime{ticker(10, true)},
		},
		{
			name: "fire-and-forget goroutine",
			body: "func run(ctx context.Context) {\n\tgo func() {\n\t\t<-ctx.Done()\n\t}()\n}\n",
			want: []syntax.Lifetime{{Line: 9, Kind: syntax.LifetimeDoneGoroutine}},
		},
		{
			name: "plain loop and plain goroutine",
			body: "func run(items []int) {\n\tfor range items {\n\t}\n\tgo func() {\n\t\tuse()\n\t}()\n}\n\nfunc use() {}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.body); !slices.Equal(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
