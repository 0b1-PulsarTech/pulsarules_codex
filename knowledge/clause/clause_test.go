package clause

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestGaps_JudgmentIsExcludedAndCounted(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	before := Gaps(idx)
	for pos := range idx.Rules {
		if idx.Rules[pos].ID == "package-roles" {
			idx.Rules[pos].Judgment = []string{"role-suffix", "controller-suffix"}
		}
	}
	after := Gaps(idx)
	if got, want := after.Judgment, before.Judgment+2; got != want {
		t.Errorf("judgment = %d, want %d", got, want)
	}
	if got, want := len(after.Clauses), len(before.Clauses)-2; got != want {
		t.Errorf("unenforced = %d, want %d", got, want)
	}
	for _, gap := range after.Clauses {
		if gap.Rule == "package-roles" &&
			(gap.Anchor == "role-suffix" || gap.Anchor == "controller-suffix") {
			t.Errorf("judgment clause listed: %+v", gap)
		}
	}
}

func TestGaps_EmbeddedClauseStatus(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	listed := map[string]bool{}
	for _, gap := range Gaps(idx).Clauses {
		listed[gap.Rule+"#"+gap.Anchor] = true
	}
	testCases := []struct {
		name   string
		clause string
		want   string
	}{
		{name: "minimalism dead code", clause: "minimalism#delete-dead-code", want: "enforced"},
		{name: "go arity", clause: "flag-arguments#small-arity", want: "enforced"},
		{name: "python arity", clause: "py-style#small-arity", want: "enforced"},
		{name: "typescript arity", clause: "ts-style#small-arity", want: "enforced"},
		{name: "dart arity", clause: "dart-style#small-arity", want: "enforced"},
		{
			name:   "go command error only",
			clause: "flag-arguments#command-error-only",
			want:   "judgment",
		},
		{
			name:   "python command error only",
			clause: "py-style#command-error-only",
			want:   "judgment",
		},
		{
			name:   "typescript command error only",
			clause: "ts-style#command-error-only",
			want:   "judgment",
		},
		{
			name:   "dart command error only",
			clause: "dart-style#command-error-only",
			want:   "judgment",
		},
		{name: "go inferred generics", clause: "effective-go#infer-generics", want: "judgment"},
		{name: "typescript inferred generics", clause: "ts-style#infer-generics", want: "judgment"},
		{name: "dart inferred generics", clause: "dart-style#infer-generics", want: "judgment"},
		{
			name:   "python framework names are no clause",
			clause: "py-style#framework-names",
			want:   "absent",
		},
		{
			name:   "typescript framework names are no clause",
			clause: "ts-style#framework-names",
			want:   "absent",
		},
		{
			name:   "dart framework names are no clause",
			clause: "dart-style#framework-names",
			want:   "absent",
		},
		{
			name:   "go colocated tests need config",
			clause: "naming#colocated-tests",
			want:   "unenforced",
		},
		{name: "go package names stay a gap", clause: "naming#package-names", want: "unenforced"},
		{
			name:   "python package names stay a gap",
			clause: "py-style#package-names",
			want:   "unenforced",
		},
		{
			name:   "typescript package names stay a gap",
			clause: "ts-style#package-names",
			want:   "unenforced",
		},
		{
			name:   "dart package names stay a gap",
			clause: "dart-style#package-names",
			want:   "unenforced",
		},
		{
			name:   "untyped stays a gap while the check is off",
			clause: "py-style#no-untyped",
			want:   "unenforced",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := statusOf(idx, listed, testCase.clause); got != testCase.want {
				t.Errorf("%s is %s, want %s", testCase.clause, got, testCase.want)
			}
		})
	}
}

func statusOf(idx *knowledge.Index, listed map[string]bool, ref string) string {
	ruleID, anchor, _ := strings.Cut(ref, "#")
	has := func(item Clause) bool { return item.Anchor == anchor }
	if !slices.ContainsFunc(Of(idx, ruleID), has) {
		return "absent"
	}
	if listed[ref] {
		return "unenforced"
	}
	for _, rule := range idx.Rules {
		if rule.ID == ruleID && slices.Contains(rule.Judgment, anchor) {
			return "judgment"
		}
	}
	return "enforced"
}

func TestTitles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{name: "no must section", body: "# Rule\n\n1. Not a clause.\n"},
		{
			name: "numbered items with a wrapped continuation",
			body: "{{define \"must\"}}\n1. First clause. More words.\n" +
				"2. Second clause,\n   wrapped over two lines.\n{{end}}\n3. After the end.\n",
			want: []string{"First clause.", "Second clause, wrapped over two lines."},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := titles(testCase.body); !slices.Equal(got, testCase.want) {
				t.Errorf("titles = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestEnforces(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		rule    knowledge.Rule
		clauses int
		want    bool
	}{
		{
			name:    "mapped",
			rule:    knowledge.Rule{EnforcedBy: map[string][]string{"a": {"x"}}},
			clauses: 2,
			want:    true,
		},
		{name: "unmapped", rule: knowledge.Rule{Analyzers: []string{"x", "y"}}, clauses: 2},
		{
			name:    "sole clause, sole analyzer",
			rule:    knowledge.Rule{Analyzers: []string{"x"}},
			clauses: 1,
			want:    true,
		},
		{
			name:    "sole clause, two analyzers",
			rule:    knowledge.Rule{Analyzers: []string{"x", "y"}},
			clauses: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := enforces(testCase.rule, "a", testCase.clauses); got != testCase.want {
				t.Errorf("enforces = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestOf_EmbeddedKnowledge(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	withPlainRule(t, idx)
	testCases := []struct {
		name   string
		rule   string
		number int
		anchor string
	}{
		{
			name:   "a family rule anchors by concept id",
			rule:   "types",
			number: 6,
			anchor: "domain-scalars",
		},
		{
			name:   "a hand-written rule anchors by number",
			rule:   "plain-probe",
			number: 2,
			anchor: "2",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Of(idx, testCase.rule)
			if len(got) < testCase.number {
				t.Fatalf(
					"%s has %d clauses, want at least %d",
					testCase.rule,
					len(got),
					testCase.number,
				)
			}
			if clause := got[testCase.number-1]; clause.Anchor != testCase.anchor ||
				clause.Title == "" {
				t.Errorf(
					"clause %d = %+v, want anchor %q and a title",
					testCase.number,
					clause,
					testCase.anchor,
				)
			}
		})
	}
}

func TestOf_KeepsTheWholeClauseText(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	clauses := Of(idx, "testing")
	found := slices.IndexFunc(
		clauses,
		func(item Clause) bool { return item.Anchor == "table-driven" },
	)
	if found < 0 {
		t.Fatal("testing has no table-driven clause")
	}
	want := Clause{
		Anchor: "table-driven", Number: found + 1, Title: "Table-driven by default.",
		Text: clauses[found].Title + " The collection is `testCases` and the row variable is " +
			"`testCase`, NEVER `tt` or `tests`; the fields are `name`, the input, `want` and " +
			"`wantErr`. A row's `name` is the `t.Run` name, so a failing row is identifiable by " +
			"name alone. Name locals descriptively, never `i`, `n` or `e`. Helpers call " +
			"`t.Helper()` first and accept `testing.TB`.",
	}
	if got := clauses[found]; got != want {
		t.Fatalf("Of(testing) clause = %+v, want %+v", got, want)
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
