package validate

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestNonCanonicalSections_EmbeddedIsClean(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if problems := nonCanonicalSections(idx); len(problems) != 0 {
		t.Errorf("embedded index should lint clean, got %v", problems)
	}
}

func TestNonCanonicalSections_Fixture(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind knowledge.Kind
		body string
		want string
	}{
		{"canonical define", knowledge.KindRule, `{{define "must"}}x{{end}}`, ""},
		{
			"non-canonical define", knowledge.KindRule, `{{define "musty"}}x{{end}}`,
			`rules "fixture" defines non-canonical section "musty"`,
		},
		{
			"malformed template", knowledge.KindRule, `{{define bad`,
			`rules "fixture": parse body:`,
		},
		{
			"non-canonical define in a pattern",
			knowledge.KindPattern,
			`{{define "musty"}}x{{end}}`,
			`patterns "fixture" defines non-canonical section "musty"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := newFixtureIndex(t, testCase.kind, testCase.body)
			problems := nonCanonicalSections(idx)
			if testCase.want == "" {
				if len(problems) != 0 {
					t.Errorf("problems = %v, want none", problems)
				}
				return
			}
			if len(problems) != 1 || !strings.Contains(problems[0], testCase.want) {
				t.Errorf("problems = %v, want one containing %q", problems, testCase.want)
			}
		})
	}
}

func TestCodeShapedRuleExamples_Fixture(t *testing.T) {
	t.Parallel()

	const (
		withExample = "{{define \"examples\"}}\n```go\nx := 1\n```\n{{end}}"
		noExample   = "{{define \"must\"}}\n1. Do.\n{{end}}"
	)
	testCases := []struct {
		name     string
		dir      string
		tags     string
		body     string
		wantFail bool
	}{
		{"go rule with example", "style", "go", withExample, false},
		{"go rule without section", "style", "go", noExample, true},
		{
			"example outside the section",
			"style",
			"go",
			"```go\nx := 1\n```\n{{define \"examples\"}}\nprose\n{{end}}",
			true,
		},
		{"dart rule without example", "style", "dart", noExample, true},
		{"ts rule without example", "style", "typescript", noExample, true},
		{"neutral rule needs none", "style", "style", noExample, false},
		{"go rule with comment-only fence", "style", "go", section("go", "// TODO"), true},
		{"go rule with yaml fence", "style", "go", section("yaml", "a: b"), true},
		{"go rule with prose fence", "style", "go", section("md", "prose"), true},
		{"dart rule with go fence", "style", "dart", withExample, true},
		{"dart rule with dart fence", "style", "dart", section("dart", "var x = 1;"), false},
		{"ts rule with ts fence", "style", "typescript", section("ts", "const x = 1;"), false},
		{
			"ts rule with typescript fence",
			"style",
			"typescript",
			section("typescript", "const x = 1;"),
			false,
		},
		{"ts rule with go fence", "style", "typescript", withExample, true},
		{"js rule with js fence", "style", "javascript", section("js", "const x = 1;"), false},
		{
			"js rule with javascript fence",
			"style",
			"javascript",
			section("javascript", "const x = 1;"),
			false,
		},
		{"js rule with go fence", "style", "javascript", withExample, true},
		{"svelte rule with svelte fence", "style", "svelte", section("svelte", "<p>x</p>"), false},
		{"svelte rule with ts fence", "style", "svelte", section("ts", "const x = 1;"), false},
		{"svelte rule with go fence", "style", "svelte", withExample, true},
		{"svelte rule without example", "style", "svelte", noExample, true},
		{"literal ts tag is not a language id", "style", "ts", noExample, false},
		{"process rule is exempt", "process", "go", noExample, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := newRuleIndex(t, testCase.dir, testCase.tags, testCase.body)
			problems := codeShapedRuleExamples(idx)
			gotFail := len(problems) == 1 && strings.Contains(problems[0], `rules "fixture"`)
			if gotFail != testCase.wantFail {
				t.Errorf("problems = %v, wantFail = %v", problems, testCase.wantFail)
			}
		})
	}
}

func section(lang, code string) string {
	return "{{define \"examples\"}}\n```" + lang + "\n" + code + "\n```\n{{end}}"
}
