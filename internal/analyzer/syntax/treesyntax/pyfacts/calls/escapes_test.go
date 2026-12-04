package calls

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectEscapes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Escape
	}{
		{
			name:  "returned handle",
			lines: []string{"def run():", "    sub = bus.subscribe(cb)", "    return sub"},
			want:  []syntax.Escape{{Line: 3, Name: "sub"}},
		},
		{
			name:  "handle stored on an attribute",
			lines: []string{"def run(self):", "    sub = bus.subscribe(cb)", "    self.sub = sub"},
			want:  []syntax.Escape{{Line: 3, Name: "sub"}},
		},
		{
			name:  "handle inside a returned tuple and a yield",
			lines: []string{"def run():", "    yield first", "    return second, third"},
			want: []syntax.Escape{
				{Line: 2, Name: "first"}, {Line: 3, Name: "second"}, {Line: 3, Name: "third"},
			},
		},
		{
			name:  "handle as a dict value",
			lines: []string{"def run():", "    table = {'k': sub}"},
			want:  []syntax.Escape{{Line: 2, Name: "sub"}},
		},
		{
			name:  "call argument is not an escape",
			lines: []string{"def run():", "    use(sub)", "    return sub.events()"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.lines...).Escapes; !slices.Equal(got, testCase.want) {
				t.Fatalf("escapes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollectTargets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name:  "tuple unpacking binds every name",
			lines: []string{"events, cancel = bus.subscribe(topic)"},
			want:  []string{"events", "cancel"},
		},
		{
			name:  "parenthesised pattern",
			lines: []string{"(events, cancel) = bus.subscribe(topic)"},
			want:  []string{"events", "cancel"},
		},
		{
			name:  "single name has no targets",
			lines: []string{"sub = bus.subscribe(topic)"},
		},
		{
			name:  "attribute names are skipped",
			lines: []string{"self.events, cancel = bus.subscribe(topic)"},
			want:  []string{"cancel"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Calls
			if len(got) != 1 || !slices.Equal(got[0].Targets, testCase.want) {
				t.Fatalf("calls = %+v, want targets %v", got, testCase.want)
			}
		})
	}
}
