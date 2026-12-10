package clausecheck

import (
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
			name: "rule without named clauses", rule: "git-history", clauses: []string{"1"},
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
