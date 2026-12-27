package skillgate

import "testing"

func TestRuns(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		pattern []string
		want    bool
	}{
		{"plain", "git commit -m x", []string{"git", "commit"}, true},
		{"global option with value", "git -C /repo commit -q", []string{"git", "commit"}, true},
		{"config option", "git -c user.name=x commit", []string{"git", "commit"}, true},
		{"chained", "go build ./... && git commit -m y", []string{"git", "commit"}, true},
		{"env prefix", "GIT_EDITOR=true git rebase main", []string{"git", "rebase"}, true},
		{
			"rebase continue",
			"GIT_EDITOR=true git rebase --continue",
			[]string{"git", "rebase"},
			false,
		},
		{"help", "git rebase --help", []string{"git", "rebase"}, false},
		{"inside an input", "diff <(git commit -m x) y", []string{"git", "commit"}, true},
		{"commit help", "git commit --help", []string{"git", "commit"}, false},
		{"abort", "git cherry-pick --abort", []string{"git", "cherry-pick"}, false},
		{"quit", "git cherry-pick --quit", []string{"git", "cherry-pick"}, false},
		{"unstage a path", "git reset HEAD -- file", []string{"git", "reset"}, false},
		{"unstage with --staged", "git reset --staged file", []string{"git", "reset"}, false},
		{"reset to a commit", "git reset --hard HEAD~1", []string{"git", "reset"}, true},
		{"a trailing -- alone", "git reset --hard --", []string{"git", "reset"}, true},
		{"other subcommand", "git log --grep commit", []string{"git", "commit"}, false},
		{"other tool", "echo git commit", []string{"git", "commit"}, false},
		{"absolute binary", "/usr/bin/git reset --hard", []string{"git", "reset"}, true},
		{"cherry-pick", "git cherry-pick --no-commit abc", []string{"git", "cherry-pick"}, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Runs(testCase.command, testCase.pattern); got != testCase.want {
				t.Fatalf("Runs(%q, %q) = %v, want %v", testCase.command, testCase.pattern, got,
					testCase.want)
			}
		})
	}
}
