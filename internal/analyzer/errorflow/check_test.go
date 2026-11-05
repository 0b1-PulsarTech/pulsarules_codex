package errorflow

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestIsTagged(t *testing.T) {
	t.Parallel()

	lines := []string{"// panic: why", "throw a;", "", "throw b;", "throw c; // framework: x"}
	tags := []string{"// panic:", "// framework:"}
	testCases := []struct {
		name string
		line int
		tags []string
		want bool
	}{
		{"tag on the line above", 2, tags, true},
		{"tag two lines above", 4, tags, false},
		{"tag on the same line", 5, tags, true},
		{"first line without a line above", 1, tags, true},
		{"line past the end", 9, tags, false},
		{"no tags configured", 2, nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isTagged(lines, testCase.line, testCase.tags); got != testCase.want {
				t.Fatalf("isTagged(%d) = %v, want %v", testCase.line, got, testCase.want)
			}
		})
	}
}

func TestCatchesThirdParty(t *testing.T) {
	t.Parallel()

	domain := map[string]bool{"Gone": true}
	testCases := []struct {
		name    string
		catches []syntax.Catch
		want    bool
	}{
		{"no catch", nil, false},
		{"domain only", []syntax.Catch{{Type: "Gone"}}, false},
		{"catch-all", []syntax.Catch{{Type: ""}}, true},
		{"mixed", []syntax.Catch{{Type: "Gone"}, {Type: "FormatException"}}, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := catchesThirdParty(&syntax.File{Catches: testCase.catches}, domain)
			if got != testCase.want {
				t.Fatalf("catchesThirdParty = %v, want %v", got, testCase.want)
			}
		})
	}
}
