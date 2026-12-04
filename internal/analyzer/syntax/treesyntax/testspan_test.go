package treesyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
)

func TestSummarize_TestFunctionSpanHoldsEveryComment(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want int
	}{
		{name: "leading", text: "def test_a():\n    # c\n    x = 1\n", want: 1},
		{name: "middle", text: "def test_a():\n    x = 1\n    # c\n    y = 2\n", want: 1},
		{name: "trailing", text: "def test_a():\n    x = 1\n    # c\n", want: 1},
		{name: "leading after blank", text: "def test_a():\n\n    # c\n\n    x = 1\n", want: 1},
		{name: "multiline header", text: "def test_a(\n    a,\n):\n    # c\n    x = 1\n", want: 1},
		{name: "doc above the def", text: "# c\ndef test_a():\n    x = 1\n", want: 0},
		{name: "after the function", text: "def test_a():\n    x = 1\n\n# c\n", want: 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := summarizeOne(t, testCase.text)
			got := 0
			comments := syntax.ScanComments(".py", []byte(testCase.text))
			for _, group := range lexcomments.Groups(comments) {
				if group.Inside(file.Functions[0]) {
					got++
				}
			}
			if got != testCase.want {
				t.Fatalf(
					"comments inside = %d, want %d; fn %+v",
					got,
					testCase.want,
					file.Functions[0],
				)
			}
		})
	}
}
