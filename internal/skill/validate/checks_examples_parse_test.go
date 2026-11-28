package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func newRuleIndex(tb testing.TB, dir, tags, body string) *knowledge.Index {
	tb.Helper()

	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, sub := range []string{"rules/" + dir, "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, sub), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", sub, err)
		}
	}
	writeFixtureFile(
		tb,
		filepath.Join(standards, "rules", dir, "fixture.md"),
		"---\nid: fixture\nname: Fixture\ndescription: d\ntags: ["+tags+"]\n---\n\n# Fixture\n\n"+body+"\n",
	)
	writeFixtureFile(tb, filepath.Join(standards, "skills.yaml"),
		"skills:\n  - id: s\n    name: S\n    description: d\n")
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func TestParseGoExample(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		src     string
		wantErr bool
	}{
		{"whole file", "package p\n\nfunc F() {}", false},
		{"file after leading comment", "// c\npackage p\n\nvar x = 1", false},
		{"declarations", "type A struct{ B int }\n\nfunc F() {}", false},
		{"statements", "x := 1\nif x > 0 {\n\tx++\n}", false},
		{
			"deliberately wrong design still parses",
			"func Do(flag bool) error { return nil }",
			false,
		},
		{"ellipsis placeholder", "call(a, ...)", true},
		{"prose", "this is not go", true},
		{"unbalanced file", "package p\n\nfunc F() {", true},
		{"file after block comment", "/* c */\npackage p\n\nvar x = 1", false},
		{"comment only", "// TODO", true},
		{"block comment only", "/* TODO */", true},
		{"empty", "", true},
		{"lone identifier", "hello", true},
		{"labels only", "foo:\nbar:", true},
		{"package clause only", "package p", true},
		{"wrapper escape", "}\nfunc G() {", true},
		{"wrapper escape with var", "}\nvar x = func() {", true},
		{"declaration then statement", "func F() {}\nF()", true},
		{"comment then statement", "// c\nx := 1", false},
		{"bare name then call", "hello\nrun()", false},
		{"import only", "import \"fmt\"", true},
		{"empty import group", "import ()", true},
		{"file with import only", "package p\n\nimport \"fmt\"", true},
		{"file with import and decl", "package p\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint", false},
		{"string placeholder", "\"TODO\"", true},
		{"number placeholder", "1", true},
		{"paren name", "(hello)", true},
		{"selector placeholder", "foo.bar", true},
		{"star placeholder", "*x", true},
		{"empty block", "{}", true},
		{"labelled empty block", "foo: {}", true},
		{"empty if", "if true {}", true},
		{"empty for", "for {}", true},
		{"block with call", "{\n\trun()\n}", false},
		{"if with call", "if ok {\n\trun()\n}", false},
		{"for with call", "for {\n\trun()\n}", false},
		{"if with empty then and real else", "if ok {\n} else {\n\trun()\n}", false},
		{"receive", "<-done", false},
		{"nul bytes", "x := 1\x00", true},
		{"type decl", "type T int", false},
		{"short var", "x := 1", false},
		{"blank assign", "_ = x", false},
		{"package with var", "package p; var _ int", false},
		{"func literal call", "func() {}()", false},
		{"crlf", "x := 1\r\nrun()\r\n", false},
		{"semicolon only", ";", true},
		{"labels with nothing", "foo:", true},
		{"wrapper escape then stmt", "}\nfunc G() {\nx := 1", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := parseGoExample(testCase.src)
			if (err != nil) != testCase.wantErr {
				t.Errorf("err = %v, wantErr = %v", err, testCase.wantErr)
			}
		})
	}
}

func TestExampleParses_Fixture(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		kind     knowledge.Kind
		tags     string
		body     string
		wantFail bool
	}{
		{"pattern parses", knowledge.KindPattern, "", "```go\nx := 1\n```", false},
		{"pattern broken", knowledge.KindPattern, "", "```go\ncall(a, ...)\n```", true},
		{
			"pattern text fence ignored",
			knowledge.KindPattern,
			"",
			"```text\ncall(a, ...)\n```",
			false,
		},
		{"go rule broken", knowledge.KindRule, "go", "```go\ncall(a, ...)\n```", true},
		{
			"dart rule not parsed as go",
			knowledge.KindRule,
			"dart",
			"```go\ncall(a, ...)\n```",
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := newFixtureIndex(t, testCase.kind, testCase.body)
			if testCase.kind == knowledge.KindRule {
				idx = newRuleIndex(t, "style", testCase.tags, testCase.body)
			}
			problems := exampleParses(idx)
			if gotFail := len(problems) > 0; gotFail != testCase.wantFail {
				t.Errorf("problems = %v, wantFail = %v", problems, testCase.wantFail)
			}
		})
	}
}

func TestExampleParses_FileRelativeLine(t *testing.T) {
	t.Parallel()

	idx := newRuleIndex(t, "style", "go", "```go\ncall(a, ...)\n```")
	problems := exampleParses(idx)
	if len(problems) != 1 || !strings.Contains(problems[0], "at line 10 ") {
		t.Errorf("problems = %v, want the file-relative line 10", problems)
	}
}
