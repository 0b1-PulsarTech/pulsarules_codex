package gitignore

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMode_Ensure(t *testing.T) {
	t.Parallel()

	const owned = "# Installed by pulsarules_cli\n.mcp.json\n"
	testCases := []struct {
		name     string
		mode     Mode
		seed     string
		want     string
		wantFile bool
	}{
		{"gitignore writes", ModeGitignore, "", owned, true},
		{"exclude creates nothing", ModeExclude, "", "", false},
		{"exclude strips owned lines", ModeExclude, "user\n" + owned, "user\n", true},
		{"exclude removes a marker-only file", ModeExclude, owned, "", false},
		{"exclude keeps user lines", ModeExclude, ".mcp.json\n", ".mcp.json\n", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			seedGitignore(t, dir, testCase.seed, nil)
			if err := testCase.mode.Ensure(dir, ".mcp.json"); err != nil {
				t.Fatalf("Ensure: %v", err)
			}
			path := filepath.Join(dir, ".gitignore")
			raw, err := os.ReadFile(path)
			if gotFile := err == nil; gotFile != testCase.wantFile {
				t.Fatalf("file present = %v, want %v", gotFile, testCase.wantFile)
			}
			if string(raw) != testCase.want {
				t.Fatalf("content = %q, want %q", raw, testCase.want)
			}
		})
	}
}

func TestMode_Ensure_ReadFailure(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		mode Mode
	}{
		{"gitignore", ModeGitignore},
		{"exclude", ModeExclude},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, ".gitignore"), 0o750); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := testCase.mode.Ensure(dir, ".mcp.json"); err == nil {
				t.Fatal("Ensure succeeded over a directory named .gitignore")
			}
		})
	}
}

func TestParseMode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		input   string
		inRepo  bool
		global  bool
		want    Mode
		wantErr error
	}{
		{"auto in repo", "auto", true, false, ModeExclude, nil},
		{"empty means auto", "", true, false, ModeExclude, nil},
		{"auto outside repo", "auto", false, false, ModeGitignore, nil},
		{"auto global in repo", "auto", true, true, ModeGitignore, nil},
		{"exclude in repo", "exclude", true, false, ModeExclude, nil},
		{"exclude outside repo", "exclude", false, false, ModeGitignore, nil},
		{"gitignore in repo", "gitignore", true, false, ModeGitignore, nil},
		{"exclude global", "exclude", true, true, ModeGitignore, nil},
		{"unknown", "tracked", true, false, ModeGitignore, ErrUnknownMode},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			scope := Scope{InRepo: testCase.inRepo, Global: testCase.global}
			got, err := ParseMode(testCase.input, scope)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("mode = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestMode_Ensure_ExcludeWritesRepoLines(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		exclude string
		sub     string
		entries []string
		want    []string
		absent  []string
	}{
		{
			"anchored entries become repo paths", "", ".claude",
			[]string{"/bin/", "/hooks/"},
			[]string{"/.claude/bin/", "/.claude/hooks/"},
			nil,
		},
		{
			"a plain name stays inside the dir", "", ".claude/skills/acme",
			[]string{"SKILL.md", ".gitignore"},
			[]string{"/.claude/skills/acme/SKILL.md"},
			[]string{".gitignore"},
		},
		{
			"a wholesale parent covers the entries",
			"# pulsarules_cli\n/.claude/\n# end pulsarules_cli\n", ".claude",
			[]string{"/bin/"},
			nil,
			[]string{"/.claude/bin/"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repo := t.TempDir()
			if out, err := exec.CommandContext(
				t.Context(), "git", "-C", repo, "init", "-q",
			).CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			path := filepath.Join(repo, ".git", "info", "exclude")
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(testCase.exclude), 0o600); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(repo, testCase.sub)
			if err := ModeExclude.Ensure(dir, testCase.entries...); err != nil {
				t.Fatalf("Ensure: %v", err)
			}
			assertExcludeLines(t, path, testCase.want, testCase.absent)
		})
	}
}

func assertExcludeLines(tb testing.TB, path string, want, absent []string) {
	tb.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	for _, line := range want {
		if !strings.Contains(string(raw), line+"\n") {
			tb.Errorf("exclude lacks %q:\n%s", line, raw)
		}
	}
	for _, line := range absent {
		if strings.Contains(string(raw), line) {
			tb.Errorf("exclude has %q:\n%s", line, raw)
		}
	}
}
