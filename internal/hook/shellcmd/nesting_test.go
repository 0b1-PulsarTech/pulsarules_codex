package shellcmd

import (
	"reflect"
	"testing"
)

func TestCommands_Nesting(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []Command
	}{
		{
			"a subshell is the commands inside it",
			"(cd web && git log)",
			[]Command{
				{Words: []string{"cd", "web"}, Opens: 1},
				{Words: []string{"git", "log"}, Closes: 1},
			},
		},
		{
			"a nested subshell keeps its redirect and pipe",
			"if ((a; b) > out) | c; then",
			[]Command{
				{Words: []string{"if", "a"}, Opens: 2},
				{
					Words: []string{
						"b",
					},
					Redirects: []Redirect{{Op: ">", Target: "out"}},
					Closes:    2,
				},
				{Words: []string{"c"}, Piped: true},
				{Words: []string{"then"}},
			},
		},
		{
			"parentheses of a word stay in it",
			"fn() x=(a b) $(git push) c)",
			[]Command{{Words: []string{"fn()", "x=(a", "b)", "$(git", "push)", "c)"}}},
		},
		{
			"a comment ends with its line",
			"# check it's there\ncat a#b '#c' # \"d\ne",
			[]Command{{Words: []string{"cat", "a#b", "#c"}}, {Words: []string{"e"}}},
		},
		{
			"a separator before the end of a subshell",
			"(a; ); b",
			[]Command{{Words: []string{"a"}, Opens: 1, Closes: 1}, {Words: []string{"b"}}},
		},
		{"a comment alone", "# git push", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Commands(testCase.command); !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("Commands(%q) = %+v, want %+v", testCase.command, got, testCase.want)
			}
		})
	}
}

func TestScopes(t *testing.T) {
	t.Parallel()

	var scopes Scopes[string]
	scopes.Open(Command{Opens: 2}, "outer")
	if got := scopes.Close(Command{Closes: 1}, "inner"); got != "outer" {
		t.Errorf("Close() = %q, want %q", got, "outer")
	}
	if got := scopes.Close(Command{}, "inner"); got != "inner" {
		t.Errorf("Close() with nothing to close = %q, want %q", got, "inner")
	}
	if got := scopes.Close(Command{Closes: 3}, "inner"); got != "outer" {
		t.Errorf("Close() with too many = %q, want %q", got, "outer")
	}
}
