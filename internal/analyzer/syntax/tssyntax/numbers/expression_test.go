package numbers

import (
	"slices"
	"testing"
)

func TestInExpression(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{"plain", "count * 8", []string{"8"}},
		{"empty", "  ", nil},
		{"closing tag", "/each", nil},
		{"each header", "#each Array(5) as row", []string{"5"}},
		{"each keeps nothing after as", "#each rows as row, idx (idx + 3)", nil},
		{"each with nested as", "#each (a as b) as item, 4", nil},
		{"if", "#if size > 9", []string{"9"}},
		{"else if", ":else if size > 9", []string{"9"}},
		{"bare else", ":else", nil},
		{"await then", "#await load(2) then value", []string{"2"}},
		{"then binding", ":then value", nil},
		{"snippet", "#snippet row(a, b)", nil},
		{"const", "@const half = width / 2", []string{"2"}},
		{"html", "@html text(6)", []string{"6"}},
		{"spread", "...rest(3)", []string{"3"}},
		{"unknown sigil keeps the body", "@foo 4", []string{"4"}},
		{"string digits", "'a 8'", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, number := range InExpression(testCase.body, 1) {
				got = append(got, number.Value)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("numbers = %v, want %v", got, testCase.want)
			}
		})
	}
}
