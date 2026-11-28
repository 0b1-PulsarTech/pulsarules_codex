package ide

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecClaude(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "argv.log")
	stub := "#!/bin/sh\necho \"$@\" >> " + log + "\n[ \"$6\" = bad ] && exit 3\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(stub), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	var claude ExecClaude
	if !claude.Installed() {
		t.Fatal("Installed() = false with a stub on PATH")
	}
	if err := claude.RemoveUser("goland"); err != nil {
		t.Fatalf("RemoveUser: %v", err)
	}
	if err := claude.RemoveUser("bad"); err == nil {
		t.Fatal("RemoveUser(bad) error = nil, want the exit error")
	}
	got, _ := os.ReadFile(log)
	if !strings.HasPrefix(string(got), "mcp remove --scope user -- goland\n") {
		t.Errorf("argv log = %q", got)
	}
	t.Setenv("PATH", t.TempDir())
	if claude.Installed() {
		t.Error("Installed() = true with an empty PATH")
	}
}

func TestExecClaude_Stderr(t *testing.T) {
	testCases := []struct {
		name    string
		stderr  string
		want    string
		notWant string
	}{
		{
			name:    "first line only",
			stderr:  "No MCP server found\\nsecond line",
			want:    `"No MCP server found"`,
			notWant: "second",
		},
		{name: "trimmed", stderr: "  padded  ", want: `"padded"`},
		{
			name:    "truncated",
			stderr:  strings.Repeat("x", 500),
			want:    strings.Repeat("x", 200) + `"`,
			notWant: strings.Repeat("x", 201),
		},
		{name: "control bytes quoted", stderr: "a\\033[31mb", want: `a\x1b[31mb`, notWant: "\x1b"},
		{name: "empty", stderr: "", notWant: "stderr"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			stub := "#!/bin/sh\nprintf '" + testCase.stderr + "' >&2\nexit 1\n"
			if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(stub), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			err := ExecClaude{}.RemoveUser("jb")
			if err == nil {
				t.Fatal("RemoveUser() error = nil")
			}
			if testCase.want != "" && !strings.Contains(err.Error(), testCase.want) {
				t.Errorf("error %q lacks %q", err, testCase.want)
			}
			if testCase.notWant != "" && strings.Contains(err.Error(), testCase.notWant) {
				t.Errorf("error %q contains %q", err, testCase.notWant)
			}
		})
	}
}
