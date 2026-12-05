package family

import (
	"slices"
	"testing"
)

func TestSplitSections(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{"flat", "# One\n\n## Two\n\n### Three\n", []string{"1:One", "2:Two", "3:Three"}},
		{"fenced heading ignored", "## A\n```go\n## B\n```\n## C\n", []string{"2:A", "2:C"}},
		{"tilde fence", "## A\n~~~\n### B\n~~~\n", []string{"2:A"}},
		{"unclosed fence swallows", "## A\n```\n## B\n", []string{"2:A"}},
		{"no heading", "plain\ntext\n", nil},
		{"hash without space is text", "#tag\n## A\n", []string{"2:A"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, sections := splitSections(testCase.body, 1)
			var got []string
			for _, sec := range sections {
				got = append(got, string(rune('0'+sec.level))+":"+sec.title)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("headings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSplitSections_Lines(t *testing.T) {
	t.Parallel()

	preamble, sections := splitSections("intro\n\n## A\nx\n", 10)
	if len(preamble) != 2 || preamble[0].line != 10 {
		t.Fatalf("preamble = %v, want 2 lines starting at 10", preamble)
	}
	if sections[0].line != 12 || sections[0].body[0].line != 13 {
		t.Errorf("section line = %d body = %v, want 12 and 13", sections[0].line, sections[0].body)
	}
}
