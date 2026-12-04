package subscription

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type analyzeCase struct {
	name string
	body string
	want []int
}

func leakCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "handle never closed",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tuse(sub.Events())\n}\n",
			want: []int{4},
		},
		{
			name: "handle and error never closed",
			body: "func run() error {\n\tsub, err := hub.Subscribe(ctx)\n\tif err != nil {\n\t\treturn err\n\t}\n\tuse(sub.Events())\n\treturn nil\n}\n",
			want: []int{4},
		},
		{
			name: "cancel func never called",
			body: "func run() {\n\tevents, cancel := bus.Subscribe(topic)\n\tuse(events)\n}\n",
			want: []int{4},
		},
		{
			name: "closure body subscription never closed",
			body: "func run() {\n\tgo func() {\n\t\tsub := hub.Subscriber(ctx)\n\t\tuse(sub.Events())\n\t}()\n}\n",
			want: []int{5},
		},
		{
			name: "handle passed to the subscribe call that attaches it",
			body: "func run() {\n\tsub := hub.Subscriber(ctx)\n\thub.Subscribe(sub, \"conv-1\")\n\tuse(sub.Events())\n}\n",
			want: []int{4},
		},
		{
			name: "error named with an Err suffix is not the handle",
			body: "func run() error {\n\tsub, subErr := hub.Subscribe(ctx)\n\tif subErr != nil {\n\t\treturn subErr\n\t}\n\tuse(sub.Events())\n\treturn nil\n}\n",
			want: []int{4},
		},
		{
			name: "ctx parameter from the caller is not a release",
			body: "func run(ctx context.Context) {\n\tsub := hub.Subscriber(ctx)\n\tuse(sub.Events())\n}\n",
			want: []int{4},
		},
		{
			name: "derived ctx whose cancel is never called",
			body: "func run() {\n\tctx, cancel := context.WithCancel(parent)\n\tsub := hub.Subscriber(ctx)\n\tuse(sub.Events())\n}\n",
			want: []int{5},
		},
		{
			name: "two leaks on one line are both reported",
			body: "func run() {\n\tfirst, second := hub.Subscribe(a), hub.Subscribe(b)\n\tuse(first.Events(), second.Events())\n}\n",
			want: []int{4, 4},
		},
		{
			name: "var declared handle never closed",
			body: "func run() {\n\tvar sub = hub.Subscriber(ctx)\n\tuse(sub.Events())\n}\n",
			want: []int{4},
		},
		{
			name: "var declared handle and error never closed",
			body: "func run() error {\n\tvar sub, err = hub.Subscribe(ctx)\n\tif err != nil {\n\t\treturn err\n\t}\n\tuse(sub.Events())\n\treturn nil\n}\n",
			want: []int{4},
		},
		{
			name: "close in another function does not count",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tuse(sub.Events())\n}\n\nfunc stop(sub *Sub) {\n\tsub.Close()\n}\n",
			want: []int{4},
		},
	}
}

func cleanCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "derived ctx with a deferred cancel",
			body: "func run() {\n\tctx, cancel := context.WithCancel(parent)\n\tdefer cancel()\n\tsub := hub.Subscriber(ctx)\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "derived ctx with a direct cancel call",
			body: "func run() {\n\tctx, cancel := context.WithTimeout(parent, limit)\n\tsub := hub.Subscriber(ctx)\n\tcancel()\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "derived ctx with cancel handed to cleanup",
			body: "func run(t *testing.T) {\n\tctx, cancel := context.WithCancelCause(parent)\n\tt.Cleanup(cancel)\n\tsub := hub.Subscriber(ctx)\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "test context ends with the test",
			body: "func run(t *testing.T) {\n\tctx := t.Context()\n\tsub := hub.Subscriber(ctx)\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "test context passed inline",
			body: "func run(t *testing.T) {\n\tsub := hub.Subscriber(t.Context())\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "deferred close",
			body: "func run() {\n\tsub := hub.Subscriber(ctx)\n\tdefer sub.Close()\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "unsubscribe with the handle",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tdefer hub.Unsubscribe(sub)\n}\n",
		},
		{
			name: "cancel func called in a defer",
			body: "func run() {\n\tevents, cancel := bus.Subscribe(topic)\n\tdefer cancel()\n\tuse(events)\n}\n",
		},
		{
			name: "closed on ctx with AfterFunc",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tstop := context.AfterFunc(ctx, sub.Close)\n\tuse(stop)\n}\n",
		},
		{
			name: "handle returned to the caller",
			body: "func run() (*Sub, error) {\n\tsub, err := hub.Subscribe(ctx)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\treturn sub, nil\n}\n",
		},
		{
			name: "handle stored on a field",
			body: "func (w *Worker) run() {\n\tsub := hub.Subscribe(ctx)\n\tw.sub = sub\n}\n",
		},
		{
			name: "handle wrapped in a returned literal",
			body: "func run() *Stream {\n\tsub := hub.Subscribe(ctx)\n\treturn &Stream{sub: sub}\n}\n",
		},
		{
			name: "var declared handle closed",
			body: "func run() {\n\tvar sub = hub.Subscriber(ctx)\n\tdefer sub.Close()\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "result discarded is not a bound handle",
			body: "func run() {\n\thub.Subscribe(handler)\n}\n",
		},
		{
			name: "returned straight through",
			body: "func run() *Sub {\n\treturn hub.Subscribe(ctx)\n}\n",
		},
		{
			name: "only the error is bound",
			body: "func run() error {\n\t_, err := hub.Subscribe(ctx)\n\treturn err\n}\n",
		},
		{
			name: "other call names are not subscriptions",
			body: "func run() {\n\tsub := hub.Open(ctx)\n\tuse(sub)\n}\n",
		},
	}
}

func knownLimitCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "inner shadowed handle is judged by name only",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tif ok {\n\t\tsub := other()\n\t\tsub.Close()\n\t}\n\tuse(sub.Events())\n}\n",
		},
		{
			name: "reassigned handle is judged by name only",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tsub = other()\n\tdefer sub.Close()\n}\n",
		},
		{
			name: "blank use counts as a handover",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\t_ = sub\n}\n",
		},
		{
			name: "passing the handle to a call counts as a handover",
			body: "func run() {\n\tsub := hub.Subscribe(ctx)\n\tuse(sub)\n}\n",
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(leakCases(), cleanCases(), knownLimitCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeSource(t, "package p\n\n"+testCase.body)
			lines := make([]int, 0, len(got))
			for _, found := range got {
				lines = append(lines, found.Line)
			}
			if !slices.Equal(lines, testCase.want) {
				t.Fatalf("lines got %v, want %v: %v", lines, testCase.want, got)
			}
		})
	}
}

func TestAnalyzeMessageNamesTheHandle(t *testing.T) {
	t.Parallel()

	got := analyzeSource(
		t,
		"package p\n\nfunc run() {\n\tsub := hub.Subscribe(ctx)\n\tuse(sub.Events())\n}\n",
	)
	if len(got) != 1 || !strings.Contains(got[0].Message, "sub") ||
		!strings.Contains(got[0].Message, "Subscribe") {
		t.Fatalf("message = %v", got)
	}
}

func TestAnalyzeSuggestionFitsAChannelHandle(t *testing.T) {
	t.Parallel()

	got := analyzeSource(
		t,
		"package p\n\nfunc run() {\n\tevents := bus.Subscribe(topic)\n\tfor range events {\n\t}\n}\n",
	)
	if len(got) != 1 || strings.Contains(got[0].Suggestion, "Close") {
		t.Fatalf("suggestion = %v", got)
	}
}

func analyzeSource(t *testing.T, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse("foo.go", []byte(source)); err != nil {
		t.Fatal(err)
	}
	read := func(string) ([]byte, bool) { return nil, true }
	summaries := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: "foo.go"}}, Read: read,
			Module: func() string { return "" },
		},
	)
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:       summaries,
		ChangedFiles: []pass.FileChange{{Path: "foo.go", Extension: ".go"}},
	})
}
