package correction

import "testing"

func TestSuggest(t *testing.T) {
	t.Parallel()

	known := []Known{
		{ID: "doc-comment", Kind: KindAnalyzer},
		{ID: "commits", Kind: KindRule},
		{ID: "go-style", Kind: KindRule},
	}
	testCases := []struct {
		name  string
		texts []string
		want  Suggestion
	}{
		{
			"analyzer id named",
			[]string{"fix the doc-comment finding"},
			Suggestion{KindAnalyzer, "doc-comment"},
		},
		{"rule id named", []string{"read the commits rule"}, Suggestion{KindRule, "commits"}},
		{
			"most mentioned wins",
			[]string{"commits again", "commits", "go-style"},
			Suggestion{KindRule, "commits"},
		},
		{
			"tie prefers analyzer",
			[]string{"commits and doc-comment"},
			Suggestion{KindAnalyzer, "doc-comment"},
		},
		{
			"id inside code span",
			[]string{"`doc-comment` again"},
			Suggestion{KindAnalyzer, "doc-comment"},
		},
		{"nothing named", []string{"do not add comments"}, Suggestion{KindNew, ""}},
		{
			"substring is not a mention",
			[]string{"doc-comments everywhere"},
			Suggestion{KindNew, ""},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := suggest(testCase.texts, known); got != testCase.want {
				t.Fatalf("suggest() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestSuggestion_String(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		suggestion Suggestion
		want       string
	}{
		{Suggestion{KindAnalyzer, "doc-comment"}, "analyzer doc-comment"},
		{Suggestion{KindRule, "commits"}, "rule commits"},
		{Suggestion{KindNew, ""}, "new clause candidate"},
	}
	for _, testCase := range testCases {
		if got := testCase.suggestion.String(); got != testCase.want {
			t.Errorf("String() = %q, want %q", got, testCase.want)
		}
	}
}
