package jsxmarkup

import (
	"reflect"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.MarkupNode
	}{
		{
			name: "element with className and role",
			text: `<p className="warn" role="alert">{text}</p>`,
			want: []syntax.MarkupNode{{
				Kind: syntax.MarkupElement, Name: "p", Line: 1,
				Attrs: []syntax.MarkupAttr{
					{Name: "class", Value: "warn"},
					{Name: "role", Value: "alert"},
				},
			}},
		},
		{
			name: "dynamic attribute is not a fixed value",
			text: `<p role={role}>`,
			want: []syntax.MarkupNode{{
				Kind: syntax.MarkupElement, Name: "p", Line: 1,
				Attrs: []syntax.MarkupAttr{{Name: "role", Dynamic: true}},
			}},
		},
		{
			name: "nested and self closing elements",
			text: "<div role=\"alert\">\n  <ToneNotice tone=\"error\" />\n</div>\n",
			want: []syntax.MarkupNode{
				{
					Kind: syntax.MarkupElement, Name: "div", Line: 1,
					Attrs: []syntax.MarkupAttr{{Name: "role", Value: "alert"}},
				},
				{
					Kind: syntax.MarkupElement, Name: "ToneNotice", Line: 2,
					Attrs: []syntax.MarkupAttr{{Name: "tone", Value: "error"}},
				},
			},
		},
		{
			name: "markup in a string is not markup",
			text: "const markup = '<p role=\"alert\">';\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := tsparse.Parse(testCase.text, core.ScriptKindTSX)
			lines := tsparse.NewLines(testCase.text)
			lineOf := func(pos int) int {
				return lines.Of(scanner.SkipTrivia(testCase.text, pos))
			}
			got := Collect(root.AsNode(), lineOf)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Collect = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
