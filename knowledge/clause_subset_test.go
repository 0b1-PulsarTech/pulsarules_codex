package knowledge

import (
	"strings"
	"testing"
)

func TestClauseSubset_CarriesOwnForbiddenCheckAndExamples(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	testCases := []struct {
		name      string
		rule      string
		clause    string
		wantIn    []string
		wantNotIn []string
	}{
		{
			name:   "review verdict",
			rule:   "review-findings",
			clause: "first-line-verdict",
			wantIn: []string{
				"A verdict of MERGE with a High or Medium finding open.",
				"The first line carries the counts and the verdict",
			},
			wantNotIn: []string{
				"Editing any file while reviewing.",
				"The claimed scenarios were run",
			},
		},
		{
			name: "read-only review", rule: "review-findings", clause: "read-means-read",
			wantIn:    []string{"Editing any file while reviewing."},
			wantNotIn: []string{"A verdict of MERGE"},
		},
		{
			name:   "errors example",
			rule:   "errors",
			clause: "wrap-adds-context",
			wantIn: []string{
				"a wrap that says what failed",
				"return fmt.Errorf(\"save thing: %w\", err)",
			},
			wantNotIn: []string{"a verb-led wrap, a sentinel check"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body, _, subErr := idx.ClauseSubset(testCase.rule, []string{testCase.clause})
			if subErr != nil {
				t.Fatalf("ClauseSubset: %v", subErr)
			}
			for _, want := range testCase.wantIn {
				if !strings.Contains(body, want) {
					t.Errorf("subset lacks %q:\n%s", want, body)
				}
			}
			for _, bad := range testCase.wantNotIn {
				if strings.Contains(body, bad) {
					t.Errorf("subset holds %q:\n%s", bad, body)
				}
			}
		})
	}
}
