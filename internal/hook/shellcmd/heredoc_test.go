package shellcmd

import (
	"reflect"
	"testing"
)

func TestCommands_Heredoc(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []Command
	}{
		{
			"quoted heredoc body is skipped",
			"cat > notes.sh <<'EOF'\nrg NewServer -t go\nEOF",
			[]Command{{
				Words:     []string{"cat", "<<EOF"},
				Redirects: []Redirect{{Op: ">", Target: "notes.sh"}},
			}},
		},
		{
			"heredoc body with an apostrophe then a commit",
			"cat <<EOF\nit's done\nEOF\ngit commit -m x",
			[]Command{
				{Words: []string{"cat", "<<EOF"}},
				{Words: []string{"git", "commit", "-m", "x"}},
			},
		},
		{
			"commit message heredoc",
			"git commit -F - <<'EOF'\ngrep -rn NewServer --include=*.go .\nEOF",
			[]Command{{Words: []string{"git", "commit", "-F", "-", "<<EOF"}}},
		},
		{
			"dash heredoc strips tabs",
			"cat <<-EOF\n\trg x\n\tEOF\nls",
			[]Command{{Words: []string{"cat", "<<-EOF"}}, {Words: []string{"ls"}}},
		},
		{
			"spaced delimiter",
			"cat << EOF\nrg x\nEOF",
			[]Command{{Words: []string{"cat", "<<", "EOF"}}},
		},
		{
			"double quoted delimiter",
			"cat <<\"EOF\"\nrg x\nEOF\nls",
			[]Command{{Words: []string{"cat", "<<EOF"}}, {Words: []string{"ls"}}},
		},
		{
			"pipe after the heredoc operator",
			"cat <<EOF | grep x\nbody\nEOF",
			[]Command{
				{Words: []string{"cat", "<<EOF"}},
				{Words: []string{"grep", "x"}, Piped: true},
			},
		},
		{
			"two heredocs on one line",
			"cat <<A <<B\none\nA\ntwo\nB\nls",
			[]Command{{Words: []string{"cat", "<<A", "<<B"}}, {Words: []string{"ls"}}},
		},
		{"heredoc without its delimiter is doubt", "cat <<EOF\nrg x", nil},
		{"heredoc without a delimiter word is no heredoc", "cat <<\nrg x", []Command{
			{Words: []string{"cat", "<<"}}, {Words: []string{"rg", "x"}},
		}},
		{
			"here-string is no heredoc",
			"cat <<< foo\nls",
			[]Command{
				{Words: []string{"cat"}, Redirects: []Redirect{{Op: "<<<", Target: "foo"}}},
				{Words: []string{"ls"}},
			},
		},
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

func TestCommands_Continuation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		command string
		want    []Command
	}{
		{
			"backslash newline continues the command",
			"rg \\\nNewServer",
			[]Command{{Words: []string{"rg", "NewServer"}}},
		},
		{
			"backslash newline in double quotes",
			"rg \"New\\\nServer\"",
			[]Command{{Words: []string{"rg", "NewServer"}}},
		},
		{"trailing backslash is kept", "rg a\\", []Command{{Words: []string{"rg", "a\\"}}}},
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
