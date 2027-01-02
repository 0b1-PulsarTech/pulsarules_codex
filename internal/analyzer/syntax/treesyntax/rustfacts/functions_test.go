package rustfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type shape struct {
	name, class string
	kind        syntax.FunctionKind
	line, lines int
	isNested    bool
}

func TestCollect_Functions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []shape
	}{
		{
			name:  "the line is the fn, not the attribute or comment above it",
			lines: []string{"// note", "#[inline]", "pub fn a() {", "    b();", "}"},
			want:  []shape{{name: "a", kind: syntax.FuncFunction, line: 3, lines: 3}},
		},
		{
			name:  "a multiline header does not count in the body",
			lines: []string{"fn a(", "    x: u8,", ")", "{", "}"},
			want:  []shape{{name: "a", kind: syntax.FuncFunction, line: 1, lines: 2}},
		},
		{
			name:  "a method belongs to its impl type",
			lines: []string{"impl<T> Queue<T> {", "    fn new() {}", "}"},
			want: []shape{
				{name: "new", class: "Queue", kind: syntax.FuncMethod, line: 2, lines: 1},
			},
		},
		{
			name:  "a trait signature has no body to judge",
			lines: []string{"trait Run {", "    fn run(&self);", "    fn stop(&self) {}", "}"},
			want: []shape{
				{name: "stop", class: "Run", kind: syntax.FuncMethod, line: 3, lines: 1},
			},
		},
		{
			name:  "a closure inside a function is nested",
			lines: []string{"fn a() {", "    let b = |x| x;", "}"},
			want: []shape{
				{name: "a", kind: syntax.FuncFunction, line: 1, lines: 3},
				{name: "closure", kind: syntax.FuncClosure, line: 2, lines: 1, isNested: true},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			functions := collect(t, testCase.lines...).Functions
			got := make([]shape, 0, len(functions))
			for _, fn := range functions {
				got = append(got, shape{
					name: fn.Name, class: fn.Class, kind: fn.Kind, line: fn.Line,
					lines: fn.BodyEnd - fn.BodyStart + 1, isNested: fn.Nested,
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("functions %+v, want %+v", got, testCase.want)
			}
		})
	}
}
