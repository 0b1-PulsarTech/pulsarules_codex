package dartsyntax

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestMarkupOf(t *testing.T) {
	t.Parallel()

	messageArg := syntax.Arg{Text: "message", Ident: "message", Idents: []string{"message"}}
	styleArg := syntax.Arg{
		Text: "errorStyle", Ident: "errorStyle", Idents: []string{"errorStyle"},
	}
	namedCalls := []syntax.Call{{
		Name: "Text", Line: 3,
		Args: []syntax.Arg{
			{Text: "errorStyle", Ident: "errorStyle", Idents: []string{"errorStyle"}},
			{Text: "2", Int: 2, HasInt: true},
			{Text: "true", Bool: true},
			{Text: "Colors.red", Idents: []string{"red"}},
			{Text: "getStyle()"},
			{Text: "'hi'", Str: "hi", HasStr: true, IsText: true},
		},
		Keys: []string{"style", "maxLines", "softWrap", "color", "other", "semanticsLabel"},
	}}
	testCases := []struct {
		name  string
		calls []syntax.Call
		want  []syntax.MarkupNode
	}{
		{
			name: "upper case widget call with one named arg",
			calls: []syntax.Call{{
				Name: "Text", Line: 7,
				Args: []syntax.Arg{messageArg, styleArg},
				Keys: []string{"style"},
			}},
			want: []syntax.MarkupNode{{
				Kind: syntax.MarkupElement, Name: "Text", Line: 7,
				Attrs: []syntax.MarkupAttr{{Name: "style", Value: "errorStyle"}},
			}},
		},
		{
			name: "arg key supplied directly",
			calls: []syntax.Call{{
				Name: "Text", Line: 7,
				Args: []syntax.Arg{
					messageArg,
					{
						Key: "style", Text: "errorStyle", Ident: "errorStyle",
						Idents: []string{"errorStyle"},
					},
				},
			}},
			want: []syntax.MarkupNode{{
				Kind: syntax.MarkupElement, Name: "Text", Line: 7,
				Attrs: []syntax.MarkupAttr{{Name: "style", Value: "errorStyle"}},
			}},
		},
		{
			name:  "literal, number, bool and static names stay fixed",
			calls: namedCalls,
			want: []syntax.MarkupNode{{
				Kind: syntax.MarkupElement, Name: "Text", Line: 3,
				Attrs: []syntax.MarkupAttr{
					{Name: "style", Value: "errorStyle"},
					{Name: "maxLines", Value: "2"},
					{Name: "softWrap", Value: "true"},
					{Name: "color", Value: "Colors.red"},
					{Name: "other", Value: "getStyle()", Dynamic: true},
					{Name: "semanticsLabel", Value: "hi"},
				},
			}},
		},
		{
			name: "lower case call is not a widget",
			calls: []syntax.Call{{
				Name: "errorText", Line: 1,
				Args: []syntax.Arg{messageArg},
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := markupOf(testCase.calls)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("markupOf = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
