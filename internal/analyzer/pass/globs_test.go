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

type generatedGlobsCase struct {
	name          string
	path          string
	isRead        bool
	isMarked      bool
	wantDecides   bool
	wantGenerated bool
}

func generatedGlobsCases() []generatedGlobsCase {
	return []generatedGlobsCase{
		{
			name: "project go unread unmarked",
			path: "pkg/zz_hand.go", wantDecides: true, wantGenerated: true,
		},
		{
			name: "project go unread marked",
			path: "pkg/zz_hand.go", isMarked: true, wantDecides: true, wantGenerated: true,
		},
		{
			name: "project go read unmarked",
			path: "pkg/zz_hand.go", isRead: true, wantDecides: true, wantGenerated: true,
		},
		{
			name: "project go read marked",
			path: "pkg/zz_hand.go", isRead: true, isMarked: true,
			wantDecides: true, wantGenerated: true,
		},
		{
			name: "project non-go unread unmarked",
			path: "pkg/zz_data.txt", wantDecides: true, wantGenerated: true,
		},
		{
			name: "project non-go unread marked",
			path: "pkg/zz_data.txt", isMarked: true, wantDecides: true, wantGenerated: true,
		},
		{
			name: "project non-go read unmarked",
			path: "pkg/zz_data.txt", isRead: true, wantDecides: true, wantGenerated: true,
		},
		{
			name: "project non-go read marked",
			path: "pkg/zz_data.txt", isRead: true, isMarked: true,
			wantDecides: true, wantGenerated: true,
		},
		{
			name: "default go unread unmarked",
			path: "cmd/config_gen.go", wantDecides: false, wantGenerated: true,
		},
		{
			name: "default go unread marked",
			path: "cmd/config_gen.go", isMarked: true, wantDecides: false, wantGenerated: true,
		},
		{
			name: "default go read unmarked",
			path: "cmd/config_gen.go", isRead: true, wantDecides: false, wantGenerated: false,
		},
		{
			name: "default go read marked",
			path: "cmd/config_gen.go", isRead: true, isMarked: true,
			wantDecides: false, wantGenerated: true,
		},
		{
			name: "default non-go unread unmarked",
			path: "app/x.g.dart", wantDecides: true, wantGenerated: true,
		},
		{
			name: "default non-go unread marked",
			path: "app/x.g.dart", isMarked: true, wantDecides: true, wantGenerated: true,
		},
		{
			name: "default non-go read unmarked",
			path: "app/x.g.dart", isRead: true, wantDecides: true, wantGenerated: true,
		},
		{
			name: "default non-go read marked",
			path: "app/x.g.dart", isRead: true, isMarked: true,
			wantDecides: true, wantGenerated: true,
		},
		{
			name: "not listed unread unmarked",
			path: "pkg/a.go", wantDecides: false, wantGenerated: false,
		},
		{
			name: "not listed unread marked",
			path: "pkg/a.go", isMarked: true, wantDecides: false, wantGenerated: true,
		},
		{
			name: "not listed read unmarked",
			path: "pkg/a.go", isRead: true, wantDecides: false, wantGenerated: false,
		},
		{
			name: "not listed read marked",
			path: "pkg/a.go", isRead: true, isMarked: true,
			wantDecides: false, wantGenerated: true,
		},
	}
}

func TestGeneratedGlobs(t *testing.T) {
	t.Parallel()

	defaults, problems := ParamSet{"generated": DefaultGeneratedGlobs()}.Globs("generated")
	if len(problems) != 0 {
		t.Fatalf("default globs problems = %v", problems)
	}
	project, problems := ParamSet{
		"generated": []any{"**/zz_*.go", "**/zz_*.txt"},
	}.Globs("generated")
	if len(problems) != 0 {
		t.Fatalf("project globs problems = %v", problems)
	}
	globs := GeneratedGlobs{Defaults: defaults, Project: project}
	for _, testCase := range generatedGlobsCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := globs.Decides(testCase.path); got != testCase.wantDecides {
				t.Errorf("Decides(%q) = %v, want %v", testCase.path, got, testCase.wantDecides)
			}
			got := globs.IsGenerated(testCase.path, testCase.isRead, testCase.isMarked)
			if got != testCase.wantGenerated {
				t.Errorf(
					"IsGenerated(%q, %v, %v) = %v, want %v",
					testCase.path, testCase.isRead, testCase.isMarked, got, testCase.wantGenerated,
				)
			}
		})
	}
}
