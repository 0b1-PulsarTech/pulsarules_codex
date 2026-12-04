package sends

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func collect(t *testing.T, body string) []syntax.Send {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("pkg.go", []byte("package p\n\nfunc run() {\n"+body+"}\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Collect(cache.FileSet(), file)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Send
	}{
		{
			name: "bare send outside a loop",
			body: "\tout <- evt\n",
			want: []syntax.Send{{Line: 4, Channel: "out"}},
		},
		{
			name: "range value channel field",
			body: "\tfor _, sub := range subs {\n\t\tsub.ch <- evt\n\t}\n",
			want: []syntax.Send{{
				Line: 5, Channel: "sub.ch", LoopRanged: "subs", LoopBinding: []string{"sub"},
			}},
		},
		{
			name: "range key and value both bound",
			body: "\tfor id, ch := range byID {\n\t\tch <- evt\n\t}\n",
			want: []syntax.Send{{
				Line: 5, Channel: "ch", LoopRanged: "byID", LoopBinding: []string{"id", "ch"},
			}},
		},
		{
			name: "send in a select case with default",
			body: "\tselect {\n\tcase out <- evt:\n\tdefault:\n\t}\n",
			want: []syntax.Send{{Line: 5, Channel: "out", Guard: syntax.SendWithDefault}},
		},
		{
			name: "send in a select case with a receive",
			body: "\tselect {\n\tcase out <- evt:\n\tcase <-ctx.Done():\n\t}\n",
			want: []syntax.Send{{Line: 5, Channel: "out", Guard: syntax.SendInSelect}},
		},
		{
			name: "send in a case body is bare",
			body: "\tselect {\n\tcase <-done:\n\t\tout <- evt\n\tdefault:\n\t}\n",
			want: []syntax.Send{{Line: 6, Channel: "out"}},
		},
		{
			name: "closure ends the loop context",
			body: "\tfor _, ch := range chans {\n\t\tgo func() { ch <- evt }()\n\t}\n",
			want: []syntax.Send{{Line: 5, Channel: "ch"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.body)
			if !slices.Equal(keys(got), keys(testCase.want)) {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

type sendKey struct {
	line                  int
	channel, ranged, bind string
	guard                 syntax.SelectGuard
}

func keys(sends []syntax.Send) []sendKey {
	out := make([]sendKey, 0, len(sends))
	for _, send := range sends {
		out = append(out, sendKey{
			line: send.Line, channel: send.Channel, guard: send.Guard,
			ranged: send.LoopRanged, bind: strings.Join(send.LoopBinding, ","),
		})
	}
	return out
}
