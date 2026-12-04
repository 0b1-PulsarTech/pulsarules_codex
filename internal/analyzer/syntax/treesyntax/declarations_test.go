package treesyntax

import (
	"context"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestProviderDeclarations(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		isTest bool
		want   int
	}{
		{name: "module state", want: 1},
		{name: "a test module runs top to bottom as a script", isTest: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			text := []byte("count = 0\n")
			read := func(string) ([]byte, bool) { return text, true }
			got, err := New().Summarize(context.Background(), syntax.Corpus{
				Sources: []syntax.Source{
					{Path: "pkg/m.py", Content: text, IsTest: testCase.isTest},
				},
				Read: read,
			})
			if err != nil {
				t.Fatalf("summarize: %v", err)
			}
			if count := len(got["pkg/m.py"].Declarations); count != testCase.want {
				t.Fatalf("declarations = %d, want %d", count, testCase.want)
			}
		})
	}
}
