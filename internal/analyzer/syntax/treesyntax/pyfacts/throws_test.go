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
			want:  []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "ValueError"}},
		},
		{
			name:  "raise a dotted error with a cause",
			lines: []string{"def run(err):", "    raise errors.Custom() from err"},
			want: []syntax.Throw{
				{Line: 2, Kind: syntax.ThrowRaise, Type: "errors.Custom", Chained: true},
			},
		},
		{
			name:  "raise a name",
			lines: []string{"def run(err):", "    raise err"},
			want:  []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "err"}},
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
