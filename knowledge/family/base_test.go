package family

import (
	"slices"
	"testing"
)

func TestBaseFenceLines(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []int
	}{
		{name: "no fence", body: "## Clauses\n\n### one\n\nText.\n"},
		{
			name: "fence in a clause",
			body: "## Clauses\n\n### one\n\nText.\n\n```go\nx := 1\n```\n",
			want: []int{7},
		},
		{
			name: "fence in the preamble and a check",
			body: "## Applies to\n\n```text\nx\n```\n\n## Clauses\n\n### one\n\nText.\n\n- Check: ```y```\n",
			want: []int{3, 13},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base, err := ParseBase("base.md", Source{
				Meta: []byte("family: demo\nlanguages: [go]\n"), Body: testCase.body, FirstLine: 1,
			})
			if err != nil {
				t.Fatalf("ParseBase: %v", err)
			}
			if got := base.FenceLines(); !slices.Equal(got, testCase.want) {
				t.Errorf("FenceLines = %v, want %v", got, testCase.want)
			}
		})
	}
}
