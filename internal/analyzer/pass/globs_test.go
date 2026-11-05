package pass

import "testing"

func TestParamSet_Globs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		params       ParamSet
		match        string
		wantMatch    bool
		wantProblems int
	}{
		{name: "no param matches nothing", params: nil, match: "a/b.dart"},
		{
			name: "tree pattern", params: ParamSet{"exempt": []any{"a/**"}},
			match: "a/b/c.dart", wantMatch: true,
		},
		{
			name: "comma separated string", params: ParamSet{"exempt": "x/*.go, a/**"},
			match: "a/c.dart", wantMatch: true,
		},
		{
			name:   "no pattern covers the path",
			params: ParamSet{"exempt": []any{"a/**"}},
			match:  "b/c.dart",
		},
		{
			name:   "a bad pattern is reported and the rest still match",
			params: ParamSet{"exempt": []any{"a//b", "c/**"}}, match: "c/d.dart",
			wantMatch: true, wantProblems: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			globs, problems := testCase.params.Globs("exempt")
			if got := globs.Match(testCase.match); got != testCase.wantMatch {
				t.Errorf("Match(%q) = %v, want %v", testCase.match, got, testCase.wantMatch)
			}
			if len(problems) != testCase.wantProblems {
				t.Errorf("problems = %v, want %d", problems, testCase.wantProblems)
			}
		})
	}
}
