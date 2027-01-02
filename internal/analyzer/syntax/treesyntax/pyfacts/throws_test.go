package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Throws(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Throw
	}{
		{name: "no raise", lines: []string{"def run():", "    return 1"}},
		{
			name:  "raise a constructed error",
			lines: []string{"def run():", "    raise ValueError('bad')"},
			want: []syntax.Throw{
				{Line: 2, Kind: syntax.ThrowRaise, Type: "ValueError", Grade: syntax.ThrowGeneric},
			},
		},
		{
			name:  "raise a dotted error with a cause",
			lines: []string{"def run(err):", "    raise errors.Custom() from err"},
			want: []syntax.Throw{
				{
					Line: 2, Kind: syntax.ThrowRaise, Type: "errors.Custom",
					Grade: syntax.ThrowSpecific, Chained: true,
				},
			},
		},
		{
			name:  "raise a name",
			lines: []string{"def run(err):", "    raise err"},
			want:  []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "err"}},
		},
		{
			name:  "raise a bug class",
			lines: []string{"def run():", "    raise NotImplementedError"},
			want: []syntax.Throw{
				{
					Line:  2,
					Kind:  syntax.ThrowRaise,
					Type:  "NotImplementedError",
					Grade: syntax.ThrowFault,
				},
			},
		},
		{
			name:  "raise a dotted specific error",
			lines: []string{"def run(key):", "    raise errors.Gone(key)"},
			want: []syntax.Throw{
				{
					Line:  2,
					Kind:  syntax.ThrowRaise,
					Type:  "errors.Gone",
					Grade: syntax.ThrowSpecific,
				},
			},
		},
		{
			name:  "raise what a function builds has no class",
			lines: []string{"def run():", "    raise build()"},
			want:  []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "build"}},
		},
		{
			name:  "raise a lowercase name has no class",
			lines: []string{"def run(failure):", "    raise failure"},
			want:  []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "failure"}},
		},
		{
			name:  "raise a conditional expression has no class",
			lines: []string{"def run(a):", "    raise (GoneA() if a else GoneB())"},
			want: []syntax.Throw{
				{Line: 2, Kind: syntax.ThrowRaise, Type: "(GoneA() if a else GoneB())"},
			},
		},
		{
			name:  "raise from a built owner has no class",
			lines: []string{"def run():", "    raise build().Gone()"},
			want:  []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "build().Gone"}},
		},
		{
			name: "bare raise re-raises",
			lines: []string{
				"try:", "    run()", "except ValueError:", "    raise",
			},
			want: []syntax.Throw{{Line: 4, Kind: syntax.ThrowRethrow}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collect(t, testCase.lines...)
			if !slices.Equal(file.Throws, testCase.want) {
				t.Fatalf("Throws = %+v, want %+v", file.Throws, testCase.want)
			}
			if !Caps.Has(syntax.CapThrows) {
				t.Fatalf("Caps lacks throws: %v", Caps.Names())
			}
		})
	}
}
