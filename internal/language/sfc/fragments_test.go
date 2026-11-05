package sfc

import (
	"slices"
	"testing"
)

type fragmentSpan struct {
	kind FragmentKind
	attr string
	text string
}

func TestFragments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []fragmentSpan
	}{
		{"text only", "<p>hello 2</p>", nil},
		{"mustache", "<p>{a + 1}</p>", []fragmentSpan{{Expression, "", "a + 1"}}},
		{"block header", "{#if ok}<p/>{/if}", []fragmentSpan{
			{Expression, "", "#if ok"}, {Expression, "", "/if"},
		}},
		{"unquoted expression attribute", "<i max={64} />", []fragmentSpan{
			{Expression, "", "64"},
		}},
		{"spread attribute", "<i {...rest} />", []fragmentSpan{{Expression, "", "...rest"}}},
		{"quoted attribute keeps case", `<svg viewBox="0 0 7"></svg>`, []fragmentSpan{
			{AttrText, "viewBox", "0 0 7"},
		}},
		{"single quotes", `<i min='5' />`, []fragmentSpan{{AttrText, "min", "5"}}},
		{"quoted attribute with expression", `<i w="{a * 3}%" />`, []fragmentSpan{
			{Expression, "w", "a * 3"}, {AttrText, "w", "%"},
		}},
		{"unquoted plain value", "<i min=5 />", nil},
		{"valueless attribute", "<i disabled />", nil},
		{"comment", `<!-- <i min="5" /> -->`, nil},
		{"script and style are raw", "<script>let a = {1};</script><style>a{b:2}</style>", nil},
		{"string with quotes inside mustache", `<p>{ok ? 'a="6"' : ''}</p>`, []fragmentSpan{
			{Expression, "", `ok ? 'a="6"' : ''`},
		}},
		{"unclosed mustache", "<p>{a", nil},
		{"unclosed quote", `<i min="5`, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []fragmentSpan
			for _, fragment := range Fragments(testCase.text) {
				got = append(got, fragmentSpan{
					fragment.Kind, fragment.Attr, testCase.text[fragment.Start:fragment.End],
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("fragments = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
