package shellcmd

import (
	"slices"
	"strings"
	"testing"
)

func TestGitArgs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []string
		isGit   bool
	}{
		{
			"subcommand and its arguments",
			"git push -f origin",
			[]string{"push", "-f", "origin"},
			true,
		},
		{
			"global options are dropped",
			"/usr/bin/git -C dir -c k=v --no-pager log",
			[]string{"log"},
			true,
		},
		{"no subcommand", "git --version", nil, true},
		{"a value with nothing after it", "git -C", nil, true},
		{"another command", "gh pr list", nil, false},
		{"nothing", "", nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, isGit := GitArgs(strings.Fields(testCase.command))
			if !slices.Equal(got, testCase.want) || isGit != testCase.isGit {
				t.Errorf(
					"GitArgs() = %v, %v, want %v, %v",
					got,
					isGit,
					testCase.want,
					testCase.isGit,
				)
			}
		})
	}
}
