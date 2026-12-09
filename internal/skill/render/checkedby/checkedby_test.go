package checkedby

import (
	"os"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const checkedByMust = `1. First clause stays whole.
2. Second clause wraps
   onto a continuation line.
3. Third clause is mapped to a linter and an analyzer.
4. Fourth clause is only checked for another language.
5. Fifth clause is judgment.`

func fixtureLookup(id string) ([]language.ID, bool) {
	switch id {
	case "map-order-leak", "golangci-lint":
		return []language.ID{language.Go}, true
	case "py-only":
		return []language.ID{language.Python}, true
	case "any-language":
		return nil, true
	}
	return nil, false
}

func checkedByRule() knowledge.Rule {
	return knowledge.Rule{
		ID: "fixture",
		EnforcedBy: map[string][]string{
			"one":   {"map-order-leak"},
			"two":   {"map-order-leak", "any-language"},
			"three": {"golangci-lint:nakedret", "map-order-leak", "map-order-leak"},
			"four":  {"py-only"},
		},
	}
}

func TestAnnotateChecked_Golden(t *testing.T) {
	t.Parallel()

	scope := Scope{Languages: []string{"go"}, Lookup: fixtureLookup}
	anchors := []string{"one", "two", "three", "four", "five"}
	got := Annotate(checkedByMust, checkedByRule(), anchors, scope)

	want, err := os.ReadFile("testdata/checked_by_must.golden")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got != string(want) {
		t.Errorf("annotated must section mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestAnnotateChecked_NoLookupLeavesTextAlone(t *testing.T) {
	t.Parallel()

	anchors := []string{"one", "two", "three", "four", "five"}
	got := Annotate(checkedByMust, checkedByRule(), anchors, Scope{})
	if got != checkedByMust {
		t.Errorf("got %q, want the input unchanged", got)
	}
}

func TestAnnotateChecked_IndentFollowsContentColumn(t *testing.T) {
	t.Parallel()

	rule := knowledge.Rule{ID: "fixture", EnforcedBy: map[string][]string{"one": {"file-size"}}}
	testCases := []struct {
		name string
		must string
		want string
	}{
		{
			name: "two digit number",
			must: "10. Tenth.\n    More.\n```text\nx\n```",
			want: "```\n    Checked by: file-size.",
		},
		{
			name: "one digit number",
			must: "1. First.\n   More.\n```text\nx\n```",
			want: "```\n   Checked by: file-size.",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := Scope{Lookup: registry.AnalyzerLanguages}
			got := Annotate(testCase.must, rule, []string{"one"}, scope)
			if !strings.Contains(got, testCase.want) {
				t.Errorf("want %q in:\n%s", testCase.want, got)
			}
		})
	}
}

func TestAnnotateChecked_LanguageFilter(t *testing.T) {
	t.Parallel()

	rule := knowledge.Rule{
		ID: "fixture",
		EnforcedBy: map[string][]string{
			"one": {"golangci-lint:ireturn", "file-size"},
			"two": {"golangci-lint:nakedret"},
		},
	}
	anchors := []string{"one", "two"}
	must := "1. First clause.\n2. Second clause."
	testCases := []struct {
		name      string
		languages []string
		want      string
		unwanted  string
	}{
		{
			name:      "python skill",
			languages: []string{"python"},
			want:      "Checked by: file-size.",
			unwanted:  "ireturn",
		},
		{name: "neutral skill", want: "Checked by: file-size.", unwanted: "ireturn"},
		{
			name:      "go skill",
			languages: []string{"go"},
			want:      "Checked by: ireturn, file-size.",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			scope := Scope{Languages: testCase.languages, Lookup: registry.AnalyzerLanguages}
			got := Annotate(must, rule, anchors, scope)
			if !strings.Contains(got, testCase.want) {
				t.Errorf("missing %q:\n%s", testCase.want, got)
			}
			if testCase.unwanted != "" && strings.Contains(got, testCase.unwanted) {
				t.Errorf("go-only checker %q named:\n%s", testCase.unwanted, got)
			}
			if testCase.languages == nil && strings.Contains(got, "nakedret") {
				t.Errorf("nakedret named in a neutral skill:\n%s", got)
			}
		})
	}
}
