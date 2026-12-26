package sfc

import (
	"slices"
	"testing"
)

func firstAttributes(text string) []Attribute {
	elements := Elements(text)
	if len(elements) == 0 {
		return nil
	}
	return Attributes(text, elements[0])
}

func TestAttributes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []Attribute
	}{
		{
			name: "quoted attributes",
			text: `<p class="refusal" role="alert">`,
			want: []Attribute{
				{Name: "class", Value: "refusal"},
				{Name: "role", Value: "alert"},
			},
		},
		{
			name: "directives, expression values and single quotes",
			text: `<p bind:this={box} class="warn" role="alert" tabindex='-1'>`,
			want: []Attribute{
				{Name: "bind:this", Dynamic: true},
				{Name: "class", Value: "warn"},
				{Name: "role", Value: "alert"},
				{Name: "tabindex", Value: "-1"},
			},
		},
		{
			name: "class with an interpolation keeps fixed words",
			text: `<p class="card {tone}">`,
			want: []Attribute{{Name: "class", Value: "card {tone}", Dynamic: true}},
		},
		{
			name: "expression with a nested ternary and spaces",
			text: `<p class="alert" role={announce ? 'alert' : undefined}>`,
			want: []Attribute{
				{Name: "class", Value: "alert"},
				{Name: "role", Dynamic: true},
			},
		},
		{
			name: "class directive and dynamic role",
			text: `<p class="notice" class:refusal={refused} role={refused ? 'alert' : 'status'}>`,
			want: []Attribute{
				{Name: "class", Value: "notice"},
				{Name: "class:refusal", Dynamic: true},
				{Name: "role", Dynamic: true},
			},
		},
		{
			name: "component attributes, boolean and expression values",
			text: `<ToneNotice tone="error" text={refusal} live />`,
			want: []Attribute{
				{Name: "tone", Value: "error"},
				{Name: "text", Dynamic: true},
				{Name: "live"},
			},
		},
		{
			name: "shorthand, unquoted and valueless attributes",
			text: `<p {role} data-x=plain disabled>`,
			want: []Attribute{
				{Name: "role", Dynamic: true},
				{Name: "data-x", Value: "plain"},
				{Name: "disabled"},
			},
		},
		{
			name: "spread is not an attribute",
			text: `<Comp {...props} a="b">`,
			want: []Attribute{{Name: "a", Value: "b"}},
		},
		{
			name: "style attribute stays whole",
			text: `<p style="box-shadow: var(--tectek-shadow-overlay)">`,
			want: []Attribute{
				{Name: "style", Value: "box-shadow: var(--tectek-shadow-overlay)"},
			},
		},
		{
			name: "quoted value with single quotes inside an expression",
			text: `<p class="a {x ? 'b' : 'c'}" role={ok}>`,
			want: []Attribute{
				{Name: "class", Value: "a {x ? 'b' : 'c'}", Dynamic: true},
				{Name: "role", Dynamic: true},
			},
		},
		{
			name: "no markup",
			text: "just text",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := firstAttributes(testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Attributes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
