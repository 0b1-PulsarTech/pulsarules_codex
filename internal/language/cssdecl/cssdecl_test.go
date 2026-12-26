package cssdecl

import (
	"strings"
	"testing"
)

func TestDeclarations(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []Declaration
	}{
		{
			name: "rule block and variable value",
			text: ".options {\n  box-shadow: var(--tectek-shadow-overlay);\n}",
			want: []Declaration{{Property: "box-shadow", Value: "var(--tectek-shadow-overlay)"}},
		},
		{
			name: "selector with colon is never a property",
			text: "a:hover {\n  color: red;\n}",
			want: []Declaration{{Property: "color", Value: "red"}},
		},
		{
			name: "comments and scss line comment",
			text: ".a {\n  /* note */ color: red;\n  // scss note\n  margin: 0 1px;\n}",
			want: []Declaration{
				{Property: "color", Value: "red"},
				{Property: "margin", Value: "0 1px"},
			},
		},
		{
			name: "boundaries inside parentheses and strings",
			text: ".a { background: url(data:image/png;base64,abc); content: \"a;b\"; }",
			want: []Declaration{
				{Property: "background", Value: "url(data:image/png;base64,abc)"},
				{Property: "content", Value: `"a;b"`},
			},
		},
		{
			name: "comment markers inside strings and parentheses",
			text: ".a { content: \"/* not a comment */\"; " +
				"background: url(https://example.com/a.png); }",
			want: []Declaration{
				{Property: "content", Value: `"/* not a comment */"`},
				{Property: "background", Value: "url(https://example.com/a.png)"},
			},
		},
		{
			name: "last declaration without a semicolon",
			text: ".a { color: red }",
			want: []Declaration{{Property: "color", Value: "red"}},
		},
		{
			name: "at rule selector is discarded",
			text: "@media (min-width: 600px) { .a { color: red; } }",
			want: []Declaration{{Property: "color", Value: "red"}},
		},
		{
			name: "braces and semicolons inside strings",
			text: ".a { content: \"}\"; color: red; }",
			want: []Declaration{
				{Property: "content", Value: `"}"`},
				{Property: "color", Value: "red"},
			},
		},
		{
			name: "semicolon and braces inside a comment",
			text: ".a { color: red; /* ; } color: blue; */ margin: 0; }",
			want: []Declaration{
				{Property: "color", Value: "red"},
				{Property: "margin", Value: "0"},
			},
		},
		{
			name: "comment only",
			text: "/* box-shadow: var(--x); */",
		},
		{
			name: "empty rule",
			text: ".a {}",
		},
		{
			name: "empty text",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Declarations(testCase.text)
			if len(got) != len(testCase.want) {
				t.Fatalf("Declarations = %+v, want %+v", got, testCase.want)
			}
			for idx, want := range testCase.want {
				want.Start = strings.Index(testCase.text, want.Property)
				if got[idx] != want {
					t.Fatalf("declaration %d = %+v, want %+v", idx, got[idx], want)
				}
			}
		})
	}
}
