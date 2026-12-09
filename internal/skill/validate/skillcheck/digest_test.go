package skillcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func digestIndex(tb testing.TB, clauseText, digestEntry string) *knowledge.Index {
	tb.Helper()

	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, dir := range []string{"rules/style", "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	rule := "---\nid: fix-rule\nname: Fix\ndescription: fixture\n---\n\n# Fix\n\n> Fixture.\n\n" +
		"{{define \"must\"}}\n1. " + clauseText + "\n{{end}}\n"
	skills := "skills:\n  - id: fix-style\n    name: Fix\n    description: fixture\n" +
		"    languages: [go]\n    compose_rules: [fix-rule]\n    digest: [" + digestEntry + "]\n"
	files := map[string]string{"rules/style/fix-rule.md": rule, "skills.yaml": skills}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(standards, name), []byte(body), 0o644); err != nil {
			tb.Fatalf("write %s: %v", name, err)
		}
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("load fixture: %v", err)
	}
	return idx
}

func TestDigests(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		clause string
		entry  string
		want   string
	}{
		{name: "fits", clause: "Keep it short.", entry: "fix-rule#1"},
		{
			name:   "unknown clause",
			clause: "Keep it short.",
			entry:  "fix-rule#7",
			want:   `digest names an unknown clause: skill "fix-style", "fix-rule#7"`,
		},
		{
			name:   "over the ceiling",
			clause: strings.Repeat("word ", 1300) + "end.",
			entry:  "fix-rule#1",
			want:   "digest for go is",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx := digestIndex(t, testCase.clause, testCase.entry)
			assertProblem(t, Digests(idx), testCase.want)
		})
	}
}

func TestDigests_EmbeddedKnowledgeFits(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load embedded knowledge: %v", err)
	}
	assertProblem(t, Digests(idx), "")
}
