package tracker

import "testing"

func TestIsWrite(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		tool string
		want bool
	}{
		{"mcp__tracker__update_issue", true},
		{"mcp__tracker__add_comment", true},
		{"mcp__tracker__create_issue", true},
		{"mcp__tracker__link_issues", true},
		{"mcp__tracker__create_decision", false},
		{"mcp__tracker__get_briefing", false},
		{"mcp__tracker__get_issue", false},
		{"mcp__tracker__search_issues", false},
		{"mcp__tracker__update_issue_extra", false},
		{"update_issue", true},
		{"", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.tool, func(t *testing.T) {
			t.Parallel()
			if got := IsWrite(testCase.tool); got != testCase.want {
				t.Errorf("IsWrite(%q) = %v, want %v", testCase.tool, got, testCase.want)
			}
		})
	}
}

func TestIsCommit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    bool
	}{
		{"plain commit", "git commit -m fix", true},
		{"commit after a chain", "git add -A && git commit -m fix", true},
		{"extra spaces", "git   commit", true},
		{"status", "git status", false},
		{"log mentioning commits", "git log --oneline", false},
		{"empty", "", false},
		{"commit-tree plumbing", "git commit-tree abc", false},
		{"echoed text", "echo git commit", false},
		{"grep for the phrase", "grep 'git commit' x", false},
		{"global -C option", "git -C dir commit -m x", true},
		{"global -c option", "git -c k=v commit", true},
		{"global --git-dir value", "git --git-dir /x/.git commit", true},
		{"global --git-dir=value", "git --git-dir=/x/.git commit", true},
		{"flag-only global option", "git --no-pager commit", true},
		{"absolute git path", "/usr/bin/git commit -m x", true},
		{"after semicolon", "cd x; git commit", true},
		{"after pipe", "echo x | git commit -F -", true},
		{"after newline", "cd x\ngit commit", true},
		{"after or", "false || git commit", true},
		{"option then other subcommand", "git -C dir status", false},
		{"option with no subcommand", "git -C", false},
		{"apostrophe in a heredoc body", "cat <<EOF\nit's done\nEOF\ngit commit -m x", true},
		{"commit text only inside a heredoc", "cat <<EOF\ngit commit -m x\nEOF", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsCommit(testCase.command); got != testCase.want {
				t.Errorf("IsCommit(%q) = %v, want %v", testCase.command, got, testCase.want)
			}
		})
	}
}
