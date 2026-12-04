package calls

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectEscapes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Escape
	}{
		{
			name: "returned handle",
			text: "function run() {\n  const sub = bus.subscribe(cb);\n  return sub;\n}\n",
			want: []syntax.Escape{{Line: 3, Name: "sub"}},
		},
		{
			name: "handle stored on a property",
			text: "function run() {\n  const sub = bus.subscribe(cb);\n  this.sub = sub;\n}\n",
			want: []syntax.Escape{{Line: 3, Name: "sub"}},
		},
		{
			name: "handle in an object literal and an array",
			text: "const a = { sub };\nconst b = { key: other };\nconst c = [first, 1];\n",
			want: []syntax.Escape{
				{Line: 1, Name: "sub"}, {Line: 2, Name: "other"}, {Line: 3, Name: "first"},
			},
		},
		{
			name: "arrow body returns the handle",
			text: "const run = () => sub;\n",
			want: []syntax.Escape{{Line: 1, Name: "sub"}},
		},
		{
			name: "call argument is not an escape",
			text: "function run() {\n  use(sub);\n  return sub.events();\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.text).Escapes; !slices.Equal(got, testCase.want) {
				t.Fatalf("escapes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectTargets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "array destructuring",
			text: "const [events, cancel] = bus.subscribe(topic);\n",
			want: []string{"events", "cancel"},
		},
		{
			name: "object destructuring",
			text: "const { unsubscribe, extra: renamed } = bus.subscribe(topic);\n",
			want: []string{"unsubscribe", "renamed"},
		},
		{
			name: "assignment pattern",
			text: "[events, cancel] = bus.subscribe(topic);\n",
			want: []string{"events", "cancel"},
		},
		{
			name: "single name has no targets",
			text: "const sub = bus.subscribe(topic);\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.text).Calls
			if len(got) != 1 || !slices.Equal(got[0].Targets, testCase.want) {
				t.Fatalf("calls = %+v, want targets %v", got, testCase.want)
			}
		})
	}
}
