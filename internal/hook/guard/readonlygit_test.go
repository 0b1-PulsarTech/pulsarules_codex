package guard

import "testing"

func TestChangesGitState(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		command string
		want    bool
	}{
		{"git commit -m x", true},
		{"git -C app checkout main", true},
		{"cd app && git reset --hard", true},
		{"GIT_DIR=x git push", true},
		{"git status; git stash", true},
		{"tar -xf <(cd app && git archive HEAD)", true},
		{"command git commit -m x", true},
		{"sudo -u app git fetch", true},
		{"command git status", false},
		{"command -v git", false},
		{"git stash push -m x", true},
		{"git fetch", true},
		{"git branch topic", true},
		{"git branch -D topic", true},
		{"git tag v1", true},
		{"git tag -d v1", true},
		{"git remote add up url", true},
		{"git worktree add ../x", true},
		{"git config user.name acme", true},
		{"git config --unset user.name", true},
		{"git symbolic-ref HEAD refs/heads/x", true},
		{"git reflog expire --all", true},
		{"git bisect start", true},
		{"git acme-alias", true},
		{"(cd app; git commit -m x)", true},
		{"(git status)", false},
		{"(cd app && git log)", false},
		{"git status", false},
		{"git --version", false},
		{"git -C app log --oneline -5", false},
		{"git diff main...HEAD", false},
		{"git show HEAD:go.mod", false},
		{"git branch", false},
		{"git branch -avv", false},
		{"git branch --show-current", false},
		{"git branch --contains abc", false},
		{"git branch --sort=-committerdate", false},
		{"git tag", false},
		{"git tag -l v1.*", false},
		{"git tag -n3", false},
		{"git remote -v", false},
		{"git stash list", false},
		{"git worktree list", false},
		{"git config --get user.name", false},
		{"git config user.name", false},
		{"git config list", false},
		{"git symbolic-ref HEAD", false},
		{"git reflog", false},
		{"git notes show", false},
		{"git submodule status", false},
		{"echo git commit", false},
		{"go test ./...", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.command, func(t *testing.T) {
			t.Parallel()
			made := call{Tool: "Bash", Command: testCase.command}
			if got := made.changesGitState(); got != testCase.want {
				t.Errorf("changesGitState() = %v, want %v", got, testCase.want)
			}
		})
	}
	if (call{Tool: "Read", Command: "git commit"}).changesGitState() {
		t.Error("a tool other than the shell was judged")
	}
}
