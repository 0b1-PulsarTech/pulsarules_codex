package knowledge

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
)

func patternFamilyStandards() fstest.MapFS {
	return fstest.MapFS{
		"skills.yaml": {Data: []byte("skills:\n  - id: demo\n    name: Demo\n" +
			"    description: A demo skill.\n    compose_patterns: [demo-pattern]\n")},
		"families/demo-pattern/base.md": {
			Data: []byte("---\nfamily: demo-pattern\nlanguages: [go]\n---\n\n" +
				"## Applies to\n\nApplies to: demos.\n\n## Clauses\n\n### only\n\nDo it.\n\n" +
				"- Forbidden: Skipping it.\n\n## Recipe\n\nGeneric recipe.\n\n## Outputs\n\n- A demo.\n"),
		},
		"families/demo-pattern/go/demo-pattern.md": {
			Data: []byte("---\nid: demo-pattern\nname: Demo\n" +
				"description: A demo pattern.\ntags: [go]\ntarget: patterns/demo/demo-pattern.md\n---\n\n" +
				"# Demo\n\n> A demo.\n\n## When\n\n- Demoing.\n\n## Clauses\n\n### only\n"),
		},
		"families/demo-pattern/go/demo-pattern.recipe.md": {Data: []byte("```go\nx := 1\n```\n")},
	}
}

func TestReadFamilies_PatternTarget(t *testing.T) {
	t.Parallel()

	idx, err := readIndex(patternFamilyStandards(), kindsOptional)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	pattern, ok := idx.Pattern("demo-pattern")
	if !ok || pattern.Path != "patterns/demo/demo-pattern.md" || pattern.Name != "Demo" {
		t.Errorf("pattern = %+v, ok = %v, want the target path and name", pattern, ok)
	}
	if idx.RuleExists("demo-pattern") {
		t.Errorf("a patterns/ target registered a rule")
	}
	body := idx.Body(KindPattern, "demo-pattern")
	for _, want := range []string{
		"{{define \"recipe\"}}\nGeneric recipe.\n\n```go\nx := 1\n```\n{{end}}\n",
		"{{define \"outputs\"}}\n- A demo.\n{{end}}\n",
		"{{define \"forbidden\"}}\n- Skipping it.\n{{end}}\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
	if got := idx.Summary(KindPattern, "demo-pattern"); got != "A demo." {
		t.Errorf("summary = %q, want %q", got, "A demo.")
	}
}

func TestReadFamilies_PatternDuplicate(t *testing.T) {
	t.Parallel()

	files := patternFamilyStandards()
	files["patterns/demo/demo-pattern.md"] = &fstest.MapFile{Data: []byte(
		"---\nid: demo-pattern\nname: Dup\ndescription: d\n---\n\n# Dup\n\n> d\n",
	)}
	if _, err := readIndex(files, kindsOptional); err == nil ||
		!strings.Contains(err.Error(), "demo-pattern") {
		t.Errorf("readIndex error = %v, want a duplicate id error naming demo-pattern", err)
	}
}

func TestClauseSubset_PatternFamilyDoesNotShadowARule(t *testing.T) {
	t.Parallel()

	files := patternFamilyStandards()
	files["rules/demo/demo-pattern.md"] = &fstest.MapFile{Data: []byte(
		"---\nid: demo-pattern\nname: Plain\ndescription: d\n---\n\n# Plain\n\n> d\n",
	)}
	idx, err := readIndex(files, kindsOptional)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	_, _, err = idx.ClauseSubset("demo-pattern", []string{"only"})
	if !errors.Is(err, ErrNotFamilyRule) {
		t.Errorf("ClauseSubset error = %v, want ErrNotFamilyRule", err)
	}
}
