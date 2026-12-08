package correction

import (
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want string
	}{
		{"lowercase and fold accents", "NÃO Faça Isso", "nao faca isso"},
		{"fenced code removed", "never do\n```go\nx := 1\n```\nthis", "never do this"},
		{"inline code removed", "never call `rm -rf` here", "never call here"},
		{"paths removed", "never edit internal/cli/table.go or ~/x", "never edit or"},
		{"urls removed", "never fetch https://example.test/a now", "never fetch now"},
		{"whitespace collapsed", "a   b\n\nc", "a b c"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Normalize(testCase.text); got != testCase.want {
				t.Fatalf("Normalize(%q) = %q, want %q", testCase.text, got, testCase.want)
			}
		})
	}
}

func TestContentWords(t *testing.T) {
	t.Parallel()

	got := contentWords("Never add a comment to the function, never!", stopwords())
	want := []string{"add", "comment", "function"}
	if !slices.Equal(got, want) {
		t.Fatalf("contentWords() = %v, want %v", got, want)
	}
}
