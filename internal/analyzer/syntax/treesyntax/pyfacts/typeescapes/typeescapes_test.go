package typeescapes

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collect(t *testing.T, lines ...string) []syntax.TypeEscape {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, source)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	untyped := func(line int) syntax.TypeEscape {
		return syntax.TypeEscape{Line: line, Kind: syntax.EscapeUntyped, Text: "Any"}
	}
	cast := func(line int, text, operand string) syntax.TypeEscape {
		return syntax.TypeEscape{Line: line, Kind: syntax.EscapeCast, Text: text, Operand: operand}
	}
	testCases := []struct {
		name  string
		lines []string
		want  []syntax.TypeEscape
	}{
		{
			name:  "parameter and result",
			lines: []string{"def load(raw: Any) -> Any:", "    return raw"},
			want:  []syntax.TypeEscape{untyped(1), untyped(1)},
		},
		{
			name:  "generic argument in a variable",
			lines: []string{"attrs: dict[str, Any] = {}"},
			want:  []syntax.TypeEscape{untyped(1)},
		},
		{
			name:  "qualified spelling",
			lines: []string{"def load(raw: typing.Any) -> None:", "    pass"},
			want:  []syntax.TypeEscape{untyped(1)},
		},
		{
			name:  "typing cast",
			lines: []string{"user = cast(User, raw)"},
			want:  []syntax.TypeEscape{cast(1, "User", "raw")},
		},
		{
			name:  "qualified cast",
			lines: []string{"user = typing.cast(User, load())"},
			want:  []syntax.TypeEscape{cast(1, "User", "load()")},
		},
		{
			name:  "object is the opaque type",
			lines: []string{"def load(raw: object) -> str:", "    return ''"},
		},
		{name: "any as a value is not an annotation", lines: []string{"hint = Any"}},
		{name: "cast with no operand", lines: []string{"user = cast(User)"}},
		{name: "other call", lines: []string{"user = recast(User, raw)"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := collect(t, testCase.lines...); !slices.Equal(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
