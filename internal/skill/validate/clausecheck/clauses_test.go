package clausecheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestClauseProblems(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	withPlainRule(t, idx)
	testCases := []struct {
		name    string
		rule    string
		clauses []string
		want    string
	}{
		{name: "known clauses", rule: "errors", clauses: []string{"result-form", "log-once"}},
		{
			name: "unknown clause", rule: "errors", clauses: []string{"nope"},
			want: `has no clause "nope"`,
		},
		{
			name: "rule without named clauses", rule: "plain-probe", clauses: []string{"1"},
			want: "rule has no named clauses",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			probe := knowledge.Skill{
				ID: "probe", ComposeRules: []string{testCase.rule},
				ComposeClauses: map[string][]string{testCase.rule: testCase.clauses},
			}
			got := strings.Join(clauseProblems(idx, probe), "\n")
			if got == "" != (testCase.want == "") || !strings.Contains(got, testCase.want) {
				t.Errorf("problems = %q, want to contain %q", got, testCase.want)
			}
		})
	}
}

func withPlainRule(tb testing.TB, idx *knowledge.Index) {
	tb.Helper()

	dir := tb.TempDir()
	files := map[string]string{
		"overlay.yaml":          "name: acme\nversion: 1\n",
		"standards/skills.yaml": "skills: []\n",
		"standards/rules/plain-probe.md": "---\nid: plain-probe\nname: Plain probe\n" +
			"description: A rule written by hand.\n---\n\n# Plain probe\n\n> A plain rule.\n\n" +
			"{{define \"must\"}}\n1. First clause.\n2. Second clause.\n{{end}}\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", path, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			tb.Fatalf("write %s: %v", path, err)
		}
	}
	overlay, err := knowledge.LoadOverlay(dir)
	if err != nil {
		tb.Fatalf("LoadOverlay: %v", err)
	}
	if err = idx.Merge(overlay.Index); err != nil {
		tb.Fatalf("Merge: %v", err)
	}
}
