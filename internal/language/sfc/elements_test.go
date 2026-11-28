package sfc

import (
	"slices"
	"testing"
)

func TestElements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []Element
	}{
		{name: "plain tags", text: "<div>\n<button>x</button>\n</div>", want: []Element{
			{Name: "div", Start: 0}, {Name: "button", Start: 6},
		}},
		{name: "component keeps its case", text: "<Button on:click={go} />", want: []Element{
			{Name: "Button", Start: 0},
		}},
		{
			name: "script and style bodies are skipped",
			text: "<script>\nconst a = '<input>'\n</script>\n<style>\n/* <table> */\n</style>\n<input />",
			want: []Element{
				{Name: "script", Start: 0}, {Name: "style", Start: 39}, {Name: "input", Start: 70},
			},
		},
		{name: "comment is skipped", text: "<!-- <button> -->\n<p>", want: []Element{
			{Name: "p", Start: 18},
		}},
		{
			name: "expression and attribute values are skipped",
			text: "{#if a < b}<span title=\"<input>\">{x}</span>{/if}",
			want: []Element{
				{Name: "span", Start: 11},
			},
		},
		{name: "no markup", text: "just text", want: nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Elements(testCase.text); !slices.Equal(got, testCase.want) {
				t.Fatalf("Elements = %v, want %v", got, testCase.want)
			}
		})
	}
}
