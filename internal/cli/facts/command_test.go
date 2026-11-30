package facts

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func boundCommand(t *testing.T, args ...string) *Command {
	t.Helper()

	cmd := &Command{}
	fs := flag.NewFlagSet("facts", flag.ContinueOnError)
	cmd.Bind(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cmd
}

func noFile(string) (*projectfile.File, error) { return &projectfile.File{}, nil }

func TestCommand_Run_PrintsEveryFact(t *testing.T) {
	t.Parallel()

	root, home := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.test/acme\n\ngo 1.27\n")
	writeFile(t, filepath.Join(root, "main.go"), "package main\n")
	writeFile(t, filepath.Join(root, ".mcp.json"),
		`{"mcpServers":{"nav":{"command":"gopls","args":["mcp"],"env":{"TOKEN":"s3cret-value"}}}}`)
	writeFile(t, filepath.Join(root, ".claude", "skills", "alpha", "SKILL.md"), "# alpha\n")
	writeFile(t, filepath.Join(home, ".claude", "skills", "beta", "SKILL.md"), "# beta\n")
	load := func(string) (*projectfile.File, error) {
		return &projectfile.File{SkipDirs: []string{"scratch"}}, nil
	}

	var out bytes.Buffer
	err := boundCommand(
		t,
		"--project",
		root,
	).Run(&out, Collaborators{LoadFile: load, Env: flags.Environment{Home: home}})
	if err != nil {
		t.Fatalf("Run() = %v", err)
	}

	for _, want := range []string{
		"languages: go (origin detected)",
		"module go: .",
		"mcp: nav (command gopls)",
		"skill: alpha",
		"skill: beta",
		"skip-dirs: ",
		"scratch",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "s3cret-value") {
		t.Errorf("output leaks a server env value:\n%s", out.String())
	}
}

func TestCommand_Run_Failures(t *testing.T) {
	t.Parallel()

	loadErr := errors.New("boom: broken config")
	testCases := []struct {
		name    string
		project string
		load    func(string) (*projectfile.File, error)
		wantErr error
	}{
		{
			name: "config load failure", project: t.TempDir(), wantErr: loadErr,
			load: func(string) (*projectfile.File, error) { return nil, loadErr },
		},
		{name: "unreadable project", project: filepath.Join(t.TempDir(), "gone"), load: noFile},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			err := boundCommand(t, "--project", testCase.project).
				Run(&out, Collaborators{LoadFile: testCase.load})
			if err == nil {
				t.Fatalf("Run() = nil, want an error; output %q", out.String())
			}
			if testCase.wantErr != nil && !errors.Is(err, testCase.wantErr) {
				t.Errorf("Run() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestCommand_Bind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
		want string
	}{
		{name: "default is the working directory", want: "."},
		{name: "project", args: []string{"--project", "p"}, want: "p"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := boundCommand(t, testCase.args...).ProjectDir(); got != testCase.want {
				t.Errorf("ProjectDir() = %q, want %q", got, testCase.want)
			}
		})
	}
}
