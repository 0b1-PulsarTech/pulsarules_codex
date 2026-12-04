package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func newCounterpartIndex(tb testing.TB, frontmatter string) *knowledge.Index {
	tb.Helper()

	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, dir := range []string{"rules", "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	writeFixtureFile(tb, filepath.Join(standards, "rules", "errors.md"),
		"---\nid: errors\nname: Errors\ndescription: d\ntags: [go, errors]\n---\n\n# Errors\n")
	writeFixtureFile(tb, filepath.Join(standards, "rules", "fixture.md"),
		"---\nid: fixture\nname: Fixture\ndescription: d\n"+frontmatter+"---\n\n# Fixture\n")
	writeFixtureFile(tb, filepath.Join(standards, "skills.yaml"),
		"skills:\n  - id: s\n    name: S\n    description: d\n")
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func TestGoCounterpart_EmbeddedIsClean(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if problems := goCounterparts(idx); len(problems) != 0 {
		t.Errorf("every non-Go rule should name its Go counterpart, got %v", problems)
	}
}

func TestGoCounterpart_Fixture(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		frontmatter string
		want        string
	}{
		{"go rule needs no key", "tags: [go]\n", ""},
		{"untagged rule needs no key", "", ""},
		{"dart rule names a counterpart", "tags: [dart]\ngo_counterpart: errors\n", ""},
		{
			"dart rule with a reason for none",
			"tags: [dart]\ngo_counterpart: none\ngo_counterpart_reason: no Go equivalent\n",
			"",
		},
		{
			"dart rule without the key", "tags: [dart]\n",
			`rules "fixture" is tagged dart and has no go_counterpart`,
		},
		{
			"svelte rule without the key", "tags: [svelte]\n",
			`rules "fixture" is tagged svelte and has no go_counterpart`,
		},
		{
			"unknown counterpart", "tags: [dart]\ngo_counterpart: nope\n",
			`go_counterpart "nope" is not a rule`,
		},
		{
			"none without a reason", "tags: [dart]\ngo_counterpart: none\n",
			"go_counterpart none needs a go_counterpart_reason",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			problems := goCounterparts(newCounterpartIndex(t, testCase.frontmatter))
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
