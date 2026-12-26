package rawelement

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type selectorKey struct{ tag, property, value string }

func sameSelector(left, right selector) bool {
	leftKey := selectorKey{left.tag, left.property, left.value}
	rightKey := selectorKey{right.tag, right.property, right.value}
	return leftKey == rightKey &&
		slices.Equal(left.classes, right.classes) &&
		slices.Equal(left.attrs, right.attrs)
}

func TestParseSelector(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		text   string
		want   selector
		wantOK bool
	}{
		{name: "tag", text: "p", want: selector{tag: "p"}, wantOK: true},
		{
			name: "tag with class and attribute",
			text: "button.primary[role=alert]",
			want: selector{
				tag: "button", classes: []string{"primary"},
				attrs: []syntax.MarkupAttr{{Name: "role", Value: "alert"}},
			},
			wantOK: true,
		},
		{
			name:   "classes only",
			text:   ".card.active",
			want:   selector{classes: []string{"card", "active"}},
			wantOK: true,
		},
		{
			name:   "attribute presence",
			text:   "[role]",
			want:   selector{attrs: []syntax.MarkupAttr{{Name: "role"}}},
			wantOK: true,
		},
		{
			name: "component tag",
			text: "ToneNotice",
			want: selector{tag: "ToneNotice"}, wantOK: true,
		},
		{
			name: "style declaration",
			text: "{box-shadow: var(--tectek-shadow-overlay)}",
			want: selector{
				property: "box-shadow", value: "var(--tectek-shadow-overlay)",
			},
			wantOK: true,
		},
		{
			name: "quoted attribute value is rejected", text: `p[role="alert"]`,
		},
		{
			name: "single quoted attribute value is rejected", text: `p[role='alert']`,
		},
		{
			name: "apostrophe in attribute value is rejected", text: `[title=don't]`,
		},
		{
			name: "attribute presence with disabled", text: "[disabled]",
			want: selector{attrs: []syntax.MarkupAttr{{Name: "disabled"}}}, wantOK: true,
		},
		{
			name: "combined element selector", text: "a.b[c=d]",
			want: selector{
				tag: "a", classes: []string{"b"},
				attrs: []syntax.MarkupAttr{{Name: "c", Value: "d"}},
			},
			wantOK: true,
		},
		{
			name: "two declarations are rejected", text: "{color: red; top: 0}",
		},
		{
			name: "nested brace is rejected", text: "{a:hover {color: red}",
		},
		{
			name: "inner closing brace is rejected", text: "{color: red}}",
		},
		{
			name: "trailing semicolon declaration", text: "{color: red;}",
			want: selector{property: "color", value: "red"}, wantOK: true,
		},
		{
			name: "semicolon inside url parentheses",
			text: "{background: url(data:image/png;base64,AAAA)}",
			want: selector{
				property: "background", value: "url(data:image/png;base64,AAAA)",
			},
			wantOK: true,
		},
		{
			name: "semicolon inside a quoted value",
			text: `{font-family: "Inter; x", sans-serif}`,
			want: selector{
				property: "font-family", value: `"Inter; x", sans-serif`,
			},
			wantOK: true,
		},
		{name: "empty value without space", text: "{color:}"},
		{name: "empty property", text: "{: red}"},
		{name: "missing colon", text: "{color}"},
		{name: "descendant combinator", text: "p > span"},
		{name: "empty match", text: ""},
		{name: "id selector", text: "#main"},
		{name: "style without value", text: "{color: }"},
		{name: "unclosed style", text: "{color: red"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := parseSelector(testCase.text)
			if ok != testCase.wantOK {
				t.Fatalf("parseSelector(%q) ok = %v, want %v", testCase.text, ok, testCase.wantOK)
			}
			if ok && !sameSelector(got, testCase.want) {
				t.Fatalf("parseSelector(%q) = %+v, want %+v",
					testCase.text, got, testCase.want)
			}
		})
	}
}

func TestSelector_Matches(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		selector string
		node     syntax.MarkupNode
		want     bool
	}{
		{
			name:     "exact tag and attribute",
			selector: "p[role=alert]",
			node: syntax.MarkupNode{
				Kind: syntax.MarkupElement, Name: "p",
				Attrs: []syntax.MarkupAttr{{Name: "role", Value: "alert"}},
			},
			want: true,
		},
		{
			name:     "tag keeps its case",
			selector: "P",
			node:     syntax.MarkupNode{Kind: syntax.MarkupElement, Name: "p"},
		},
		{
			name:     "class is a whole word",
			selector: ".card",
			node: syntax.MarkupNode{
				Kind: syntax.MarkupElement, Name: "p",
				Attrs: []syntax.MarkupAttr{{Name: "class", Value: "cardigan"}},
			},
		},
		{
			name:     "dynamic class keeps its fixed words",
			selector: "p.card[role=alert]",
			node: syntax.MarkupNode{
				Kind: syntax.MarkupElement, Name: "p",
				Attrs: []syntax.MarkupAttr{
					{Name: "class", Value: "card {tone}", Dynamic: true},
					{Name: "role", Value: "alert"},
				},
			},
			want: true,
		},
		{
			name:     "expression value never matches a fixed value",
			selector: "[role=alert]",
			node: syntax.MarkupNode{
				Kind: syntax.MarkupElement, Name: "p",
				Attrs: []syntax.MarkupAttr{{Name: "role", Dynamic: true}},
			},
		},
		{
			name:     "presence matches a dynamic attribute",
			selector: "[role]",
			node: syntax.MarkupNode{
				Kind: syntax.MarkupElement, Name: "p",
				Attrs: []syntax.MarkupAttr{{Name: "role", Dynamic: true}},
			},
			want: true,
		},
		{
			name:     "style property ignores case and important",
			selector: "{box-shadow: var(--tectek-shadow-overlay)}",
			node: syntax.MarkupNode{
				Kind:  syntax.MarkupStyle,
				Name:  "Box-Shadow",
				Value: "var(--tectek-shadow-overlay)  !important",
			},
			want: true,
		},
		{
			name:     "style value differs",
			selector: "{box-shadow: var(--tectek-shadow-overlay)}",
			node: syntax.MarkupNode{
				Kind: syntax.MarkupStyle, Name: "box-shadow",
				Value: "var(--tectek-shadow-raised)",
			},
		},
		{
			name:     "element selector does not match a style node",
			selector: "p",
			node:     syntax.MarkupNode{Kind: syntax.MarkupStyle, Name: "p"},
		},
		{
			name:     "style selector does not match an element node",
			selector: "{color: red}",
			node:     syntax.MarkupNode{Kind: syntax.MarkupElement, Name: "color"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sel, ok := parseSelector(testCase.selector)
			if !ok {
				t.Fatalf("parseSelector(%q) failed", testCase.selector)
			}
			if got := sel.matches(testCase.node); got != testCase.want {
				t.Fatalf("matches = %v, want %v", got, testCase.want)
			}
		})
	}
}
