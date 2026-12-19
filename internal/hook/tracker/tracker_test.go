package tracker

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func snakeTokens(text string) []string {
	words := strings.FieldsFunc(text, func(char rune) bool {
		return char != '_' && (char < 'a' || char > 'z')
	})
	return slices.DeleteFunc(words, func(word string) bool { return !strings.Contains(word, "_") })
}

func TestToolNamesHaveOneSource(t *testing.T) {
	t.Parallel()

	_, texts, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	known := append(WriteTools(), Briefing)
	testCases := []string{
		"hooks/tracker-start.txt", "hooks/tracker-ask.txt", "hooks/tracker-stop.txt",
		"hooks/tracker-decision.txt",
		"hooks/tracker-sync.txt.tmpl",
	}
	for _, name := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			text, textErr := texts.Text(name)
			if textErr != nil {
				t.Fatalf("read %s: %v", name, textErr)
			}
			for _, word := range snakeTokens(text) {
				if !slices.Contains(known, word) {
					t.Errorf("%s names %q, which is not in the tracker tool list", name, word)
				}
			}
		})
	}
	t.Run("readme row lists the write tools", func(t *testing.T) {
		t.Parallel()
		readme, readErr := texts.Text("hooks/README.md")
		if readErr != nil {
			t.Fatalf("read README: %v", readErr)
		}
		for line := range strings.Lines(readme) {
			if !strings.HasPrefix(line, "| `post-tracker`") {
				continue
			}
			_, tail, _ := strings.Cut(line, "ending in")
			got := slices.Sorted(slices.Values(snakeTokens(tail)))
			if !slices.Equal(got, slices.Sorted(slices.Values(WriteTools()))) {
				t.Errorf("README names %v, want %v", got, WriteTools())
			}
			return
		}
		t.Error("README has no post-tracker row")
	})
}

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

func TestIsOwnerAsk(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    bool
	}{
		{"set with an ask", "orca bot item set 3 --status needs-you --ask 'Merge?'", true},
		{"ask with equals", "orca bot item set 3 --ask='Merge?'", true},
		{"behind an env wrapper", "env FOO=1 orca bot item set 3 --ask x", true},
		{"after another command", "cd /tmp && orca bot item set 3 --ask x", true},
		{"set with no ask", "orca bot item set 3 --status done", false},
		{"comment is not an ask", "orca bot item comment 3 --comment x", false},
		{"ask quoted inside a comment", "orca bot item comment 3 --comment '--ask'", false},
		{"another tool", "gh issue edit 3 --ask x", false},
		{"too short", "orca bot", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsOwnerAsk(testCase.command); got != testCase.want {
				t.Fatalf("IsOwnerAsk(%q) = %v, want %v", testCase.command, got, testCase.want)
			}
		})
	}
}

func TestIsOwnerWrite(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    bool
	}{
		{"item add", "orca bot item add --title t", true},
		{"item set", "orca bot item set 3 --status waiting --note n", true},
		{"item comment", "orca bot item comment 3 --comment x", true},
		{"item done", "orca bot item done 3", true},
		{"item cancel", "orca bot item cancel 3 --reason r", true},
		{"reply", "orca bot reply --body x", true},
		{"post", "orca bot post --text x", true},
		{"item list is a read", "orca bot item list", false},
		{"item show is a read", "orca bot item show 3", false},
		{"bot list is a read", "orca bot list", false},
		{"not orca", "echo orca bot reply", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := IsOwnerWrite(testCase.command); got != testCase.want {
				t.Fatalf("IsOwnerWrite(%q) = %v, want %v", testCase.command, got, testCase.want)
			}
		})
	}
}
