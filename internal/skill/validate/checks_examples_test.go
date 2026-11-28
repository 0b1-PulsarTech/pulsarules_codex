package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func newFixtureIndex(tb testing.TB, kind knowledge.Kind, body string) *knowledge.Index {
	tb.Helper()

	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, dir := range []string{"rules", "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	writeFixtureFile(tb, filepath.Join(standards, string(kind), "fixture.md"),
		"---\nid: fixture\nname: Fixture\ndescription: d\n---\n\n# Fixture\n\n"+body+"\n")
	writeFixtureFile(tb, filepath.Join(standards, "skills.yaml"),
		"skills:\n  - id: s\n    name: S\n    description: d\n")
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func TestPatternExamples_EmbeddedIsClean(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if problems := patternExamples(idx); len(problems) != 0 {
		t.Errorf("every embedded pattern should carry a code example, got %v", problems)
	}
}

func TestPatternExamples_Fixture(t *testing.T) {
	t.Parallel()

	const fenceOpen = "{{define \"recipe\"}}\n"
	const fenceEnd = "\n{{end}}"
	testCases := []struct {
		name     string
		body     string
		wantFail bool
	}{
		{"go fence in recipe", fenceOpen + "```go\nx := 1\n```" + fenceEnd, false},
		{"tilde fence with go", fenceOpen + "~~~go\nx := 1\n~~~" + fenceEnd, false},
		{"fence indented 3 spaces", fenceOpen + "   ```go\n   x := 1\n   ```" + fenceEnd, false},
		{"bare tree fence only", fenceOpen + "```\napps/\n```" + fenceEnd, true},
		{"text tagged fence only", fenceOpen + "```text\napps/\n```" + fenceEnd, true},
		{"empty block", fenceOpen + "```go\n\n```" + fenceEnd, true},
		{"unclosed fence", fenceOpen + "```go\nx := 1" + fenceEnd, true},
		{"inside template comment", "{{/*\n```go\nx := 1\n```\n*/}}", true},
		{"inside html comment", "<!--\n```go\nx := 1\n```\n-->", true},
		{"indented 4 spaces", fenceOpen + "    ```go\n    x := 1\n    ```" + fenceEnd, true},
		{"prose only", "{{define \"must\"}}\n1. Do it.\n{{end}}", true},
		{"inline backticks", "{{define \"must\"}}\nUse `x`.\n{{end}}", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			problems := patternExamples(newFixtureIndex(t, knowledge.KindPattern, testCase.body))
			const want = `patterns "fixture" has no closed language-tagged fenced code example; add an example`
			gotFail := len(problems) == 1 && strings.Contains(problems[0], want)
			if gotFail != testCase.wantFail {
				t.Errorf("problems = %v, wantFail = %v", problems, testCase.wantFail)
			}
		})
	}
}

func TestGoFences(t *testing.T) {
	t.Parallel()

	body := "a\n```go\nx := 1\n```\n```text\nnope\n```\n~~~go\ny := 2\n~~~\n<!--\n```go\nz\n```\n-->\n"
	fences := goFences(body)
	escaped := goFences("```go\nv := []T{{\"{{\"}}A: 1}}\n```")
	if len(escaped) != 1 || escaped[0].text != "v := []T{{A: 1}}" {
		t.Errorf("escaped delimiters = %+v", escaped)
	}
	if len(fences) != 2 || fences[0].text != "x := 1" || fences[1].text != "y := 2" ||
		fences[0].line != 2 {
		t.Errorf("goFences = %+v, want the two live go fences", fences)
	}
}

func TestExampleFences_Lines(t *testing.T) {
	t.Parallel()

	body := "{{/*\nnote\n*/}}\n```dart\nvar x = 1;\n```\n"
	fences := exampleFences(body)
	if len(fences) != 1 || fences[0].lang != "dart" || fences[0].line != 4 {
		t.Errorf("exampleFences = %+v, want one dart fence at line 4", fences)
	}
}
