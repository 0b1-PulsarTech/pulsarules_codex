package tracker

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, name, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestConfigured(t *testing.T) {
	t.Parallel()

	const project = "/work/app"
	testCases := []struct {
		name  string
		files []string
		want  bool
	}{
		{"top-level server", []string{`{"mcpServers":{"tracker":{"command":"tracker"}}}`}, true},
		{"server among others", []string{`{"mcpServers":{"gopls":{},"tracker":{}}}`}, true},
		{
			"project scoped server",
			[]string{`{"projects":{"/work/app":{"mcpServers":{"tracker":{}}}}}`},
			true,
		},
		{
			"server of another project",
			[]string{`{"projects":{"/work/other":{"mcpServers":{"tracker":{}}}}}`},
			false,
		},
		{
			"similarly named server",
			[]string{`{"mcpServers":{"tracker-dev":{},"my-tracker":{}}}`},
			false,
		},
		{"no servers", []string{`{"mcpServers":{}}`}, false},
		{"empty object", []string{`{}`}, false},
		{"malformed json", []string{`{"mcpServers":`}, false},
		{"servers of the wrong type", []string{`{"mcpServers":["tracker"]}`}, false},
		{"second file carries it", []string{`{}`, `{"mcpServers":{"tracker":{}}}`}, true},
		{
			"malformed first file does not hide the second",
			[]string{`nope`, `{"mcpServers":{"tracker":{}}}`},
			true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			paths := make([]string, 0, len(testCase.files)+1)
			for idx, body := range testCase.files {
				paths = append(paths, writeConfig(t, "cfg"+string(rune('a'+idx))+".json", body))
			}
			if got := Configured(paths, project, ""); got != testCase.want {
				t.Errorf("Configured = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestConfigured_MissingAndEmpty(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		paths []string
	}{
		{"no paths", nil},
		{"empty path entry", []string{""}},
		{"missing file", []string{filepath.Join(t.TempDir(), "absent.json")}},
		{"directory instead of file", []string{t.TempDir()}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if Configured(testCase.paths, "/work/app", "") {
				t.Error("Configured = true, want false")
			}
		})
	}
}

func TestIsWrite(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		tool string
		want bool
	}{
		{"mcp__tracker__update_issue", true},
		{"mcp__tracker__add_comment", true},
		{"mcp__tracker__get_briefing", false},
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

func TestConfigured_CustomServer(t *testing.T) {
	t.Parallel()

	const project = "/work/app"
	testCases := []struct {
		name   string
		body   string
		server string
		want   bool
	}{
		{"custom name present", `{"mcpServers":{"acme-tracker":{}}}`, "acme-tracker", true},
		{"default name is not custom", `{"mcpServers":{"tracker":{}}}`, "acme-tracker", false},
		{"custom name absent", `{"mcpServers":{"gopls":{}}}`, "acme-tracker", false},
		{
			"project scoped custom name",
			`{"projects":{"/work/app":{"mcpServers":{"acme-tracker":{}}}}}`, "acme-tracker", true,
		},
		{"empty server means the default", `{"mcpServers":{"tracker":{}}}`, "", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			paths := []string{writeConfig(t, "cfg.json", testCase.body)}
			if got := Configured(paths, project, testCase.server); got != testCase.want {
				t.Errorf("Configured = %v, want %v", got, testCase.want)
			}
		})
	}
}
