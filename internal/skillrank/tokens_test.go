package skillrank

import (
	"slices"
	"testing"
)

func TestTokenize(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "lowercase and split",
			text: "Write the Commit-Message",
			want: []string{"writ", "commit", "messag"},
		},
		{
			name: "plural and gerund share a stem",
			text: "tests testing",
			want: []string{"test", "test"},
		},
		{name: "doubled consonant", text: "committed running", want: []string{"commit", "run"}},
		{name: "ascii fold", text: "créer café", want: []string{"creer", "caf"}},
		{name: "stopwords dropped", text: "to be or not to be", want: []string{"not"}},
		{
			name: "punctuation and digits",
			text: "main() $state go1",
			want: []string{"main", "stat", "go1"},
		},
		{name: "empty", text: "   ", want: nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := tokenize(testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("tokenize(%q) = %q, want %q", testCase.text, got, testCase.want)
			}
		})
	}
}
