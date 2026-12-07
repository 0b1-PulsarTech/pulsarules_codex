package typeescapes

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	untyped := func(line int) syntax.TypeEscape {
		return syntax.TypeEscape{Line: line, Kind: syntax.EscapeUntyped, Text: "any"}
	}
	cast := func(line int, text, operand string) syntax.TypeEscape {
		return syntax.TypeEscape{Line: line, Kind: syntax.EscapeCast, Text: text, Operand: operand}
	}
	testCases := []struct {
		name string
		text string
		want []syntax.TypeEscape
	}{
		{name: "annotation", text: "let value: any = 1;\n", want: []syntax.TypeEscape{untyped(1)}},
		{
			name: "parameter and result",
			text: "function parse(raw: any): any {\n  return raw;\n}\n",
			want: []syntax.TypeEscape{untyped(1), untyped(1)},
		},
		{
			name: "generic argument",
			text: "type Bag = Record<string, any>;\n",
			want: []syntax.TypeEscape{untyped(1)},
		},
		{
			name: "catch binding",
			text: "try {\n} catch (err: any) {\n}\n",
			want: []syntax.TypeEscape{untyped(2)},
		},
		{
			name: "as cast",
			text: "const user = payload as User;\n",
			want: []syntax.TypeEscape{cast(1, "User", "payload")},
		},
		{
			name: "angle cast",
			text: "const user = <User>payload;\n",
			want: []syntax.TypeEscape{cast(1, "User", "payload")},
		},
		{
			name: "double cast through unknown reports the outer cast",
			text: "const user = payload as unknown as User;\n",
			want: []syntax.TypeEscape{cast(1, "User", "payload as unknown")},
		},
		{name: "as const is a literal table", text: "const kinds = ['a', 'b'] as const;\n"},
		{name: "as unknown widens", text: "const raw = payload as unknown;\n"},
		{name: "satisfies is not a cast", text: "const cfg = { a: 1 } satisfies Config;\n"},
		{
			name: "unknown is the opaque type",
			text: "function parse(raw: unknown): string {\n  return '';\n}\n",
		},
		{
			name: "cast of a call",
			text: "const body = JSON.parse(raw) as Body;\n",
			want: []syntax.TypeEscape{cast(1, "Body", "JSON.parse(raw)")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Collect(tsparse.Parse(testCase.text, core.ScriptKindTS), testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Collect() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
