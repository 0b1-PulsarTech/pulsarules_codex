package calls

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectTargets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "multi-value call binds every identifier",
			body: "package p\n\nfunc run() {\n\tsub, err := hub.Subscribe(ctx)\n}\n",
			want: []string{"sub", "err"},
		},
		{
			name: "blank target is dropped",
			body: "package p\n\nfunc run() {\n\t_, cancel := hub.Subscribe(ctx)\n}\n",
			want: []string{"cancel"},
		},
		{
			name: "plain assignment form",
			body: "package p\n\nfunc run() {\n\tvar sub, err = 1, 2\n\tsub, err = hub.Subscribe(ctx)\n}\n",
			want: []string{"sub", "err"},
		},
		{
			name: "var declaration binds every identifier",
			body: "package p\n\nfunc run() {\n\tvar sub, err = hub.Subscribe(ctx)\n}\n",
			want: []string{"sub", "err"},
		},
		{
			name: "field target is not an identifier",
			body: "package p\n\nfunc run() {\n\tworker.sub, err = hub.Subscribe(ctx)\n}\n",
			want: []string{"err"},
		},
		{
			name: "single value call leaves targets empty",
			body: "package p\n\nfunc run() {\n\tsub := hub.Subscribe(ctx)\n}\n",
		},
		{
			name: "discarded call has no targets",
			body: "package p\n\nfunc run() {\n\thub.Subscribe(ctx)\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, call := range collect(t, testCase.body).Calls {
				if call.Name == "Subscribe" {
					got = call.Targets
				}
			}
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("targets got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCollectEscapes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Escape
	}{
		{
			name: "returned identifier",
			body: "package p\n\nfunc run() any {\n\treturn sub\n}\n",
			want: []syntax.Escape{{Line: 4, Name: "sub"}},
		},
		{
			name: "address and composite element",
			body: "package p\n\nfunc run() any {\n\treturn &wrap{inner: sub, other: (peer)}\n}\n",
			want: []syntax.Escape{
				{Line: 4, Name: "sub"}, {Line: 4, Name: "peer"},
			},
		},
		{
			name: "stored in a field and sent on a channel",
			body: "package p\n\nfunc run() {\n\tworker.sub = sub\n\tout <- cancel\n}\n",
			want: []syntax.Escape{{Line: 4, Name: "sub"}, {Line: 5, Name: "cancel"}},
		},
		{
			name: "alias declaration",
			body: "package p\n\nfunc run() {\n\talias := sub\n\tvar held = cancel\n}\n",
			want: []syntax.Escape{{Line: 4, Name: "sub"}, {Line: 5, Name: "cancel"}},
		},
		{
			name: "a method call on the value is not an escape",
			body: "package p\n\nfunc run() {\n\tevents := sub.Events()\n\treturn events.Len()\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.body).Escapes; !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("escapes\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}
