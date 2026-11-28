package pruneusermcp

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp/ide"
)

const claudeJSON = `{
  "numStartups": 5,
  "mcpServers": {
    "goland": {"type": "sse", "url": "http://localhost:64342/sse", "headers": {"Authorization": "Bearer abc123"}},
    "vscode": {"command": "code-mcp", "env": {"PAT": "ghp_secret"}},
    "tracker": {"type": "http", "url": "https://svc.example.test/mcp"}
  }
}
`

type claudeFake struct {
	missing bool
	failOn  string
	calls   []string
}

func (fake *claudeFake) Installed() bool { return !fake.missing }

func (fake *claudeFake) RemoveUser(name string) error {
	fake.calls = append(fake.calls, name)
	if name == fake.failOn {
		return errors.New("exit status 1")
	}
	return nil
}

func run(
	t *testing.T, env flags.Environment, claude ide.Claude, args ...string,
) (string, error) {
	t.Helper()
	cmd := New(env, claude)
	flagSet := flag.NewFlagSet("prune-user-mcp", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var out strings.Builder
	err := cmd.Run(&out)
	return out.String(), err
}

func seedHome(t *testing.T, content string) (home, path string) {
	t.Helper()
	home = t.TempDir()
	path = filepath.Join(home, ".claude.json")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return home, path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func backups(t *testing.T, home string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(home, ".claude.json.pulsarules-backup-*"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestRun_DryRunWritesNothing(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{nil, {"--dry-run"}} {
		home, path := seedHome(t, claudeJSON)
		fake := &claudeFake{}
		out, err := run(t, flags.Environment{Home: home}, fake, args...)
		if err != nil {
			t.Fatalf("Run(%v): %v", args, err)
		}
		want := "goland reason=name-match\nvscode reason=name-match\ncandidates=2\n"
		if out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
		if readFile(t, path) != claudeJSON || len(backups(t, home)) != 0 || len(fake.calls) != 0 {
			t.Errorf("dry run touched the file, a backup or claude (args %v)", args)
		}
	}
}

func TestRun_ApplyCallsClaudePerCandidate(t *testing.T) {
	t.Parallel()

	home, path := seedHome(t, claudeJSON)
	fake := &claudeFake{}
	out, err := run(t, flags.Environment{Home: home}, fake, "--apply")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !slices.Equal(fake.calls, []string{"goland", "vscode"}) {
		t.Errorf("claude calls = %v", fake.calls)
	}
	if readFile(t, path) != claudeJSON {
		t.Error("apply rewrote the claude json itself")
	}
	saved := backups(t, home)
	if len(saved) != 1 || readFile(t, saved[0]) != claudeJSON {
		t.Errorf("backups = %v, want one holding the original", saved)
	}
	for _, want := range []string{"backup: " + saved[0], "removed goland", "applied=2"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "abc123") || strings.Contains(out, "ghp_secret") {
		t.Errorf("output leaks entry content:\n%s", out)
	}
}

func TestRun_KeepSkipsNames(t *testing.T) {
	t.Parallel()

	home, _ := seedHome(t, claudeJSON)
	fake := &claudeFake{}
	env := flags.Environment{Home: home}
	if _, err := run(t, env, fake, "--apply", "--keep", "vscode,x"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !slices.Equal(fake.calls, []string{"goland"}) {
		t.Errorf("claude calls = %v, want only goland", fake.calls)
	}
}

func TestRun_NothingToPrune(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
	}{
		{
			name:    "no ide entry",
			content: `{"mcpServers":{"tracker":{"type":"http","url":"https://svc.example.test/mcp"}}}`,
		},
		{name: "file absent"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			home, _ := seedHome(t, testCase.content)
			out, err := run(t, flags.Environment{Home: home}, &claudeFake{}, "--apply")
			if err != nil || !strings.Contains(out, "nothing to prune") {
				t.Errorf("Run() = %q, %v, want nothing to prune", out, err)
			}
			if len(backups(t, home)) != 0 {
				t.Error("a backup was written for nothing")
			}
		})
	}
}

func TestRun_ClaudeMissing(t *testing.T) {
	t.Parallel()

	home, path := seedHome(t, claudeJSON)
	out, err := run(t, flags.Environment{Home: home}, &claudeFake{missing: true}, "--apply")
	if !errors.Is(err, ide.ErrClaudeMissing) {
		t.Fatalf("Run() error = %v, want ErrClaudeMissing", err)
	}
	for _, want := range []string{
		"claude mcp remove --scope user -- 'goland'\n", "claude mcp remove --scope user -- 'vscode'\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks the remedy %q:\n%s", want, out)
		}
	}
	if readFile(t, path) != claudeJSON || len(backups(t, home)) != 0 {
		t.Error("a missing claude changed the file or wrote a backup")
	}
}

func TestRun_PartialFailure(t *testing.T) {
	t.Parallel()

	home, _ := seedHome(t, claudeJSON)
	out, err := run(t, flags.Environment{Home: home}, &claudeFake{failOn: "goland"}, "--apply")
	if !errors.Is(err, ide.ErrRemove) {
		t.Fatalf("Run() error = %v, want ErrRemove", err)
	}
	for _, want := range []string{"removed vscode\n", "failed goland\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "applied=") {
		t.Errorf("output claims success:\n%s", out)
	}
}

func TestRun_Errors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		args    []string
		wantErr error
	}{
		{name: "malformed json", content: `{"mcpServers":`, args: []string{"--apply"}},
		{
			name: "both flags", content: claudeJSON, args: []string{"--apply", "--dry-run"},
			wantErr: command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			home, path := seedHome(t, testCase.content)
			fake := &claudeFake{}
			_, err := run(t, flags.Environment{Home: home}, fake, testCase.args...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("Run() error = %v, want %v", err, testCase.wantErr)
			}
			if readFile(t, path) != testCase.content || len(backups(t, home)) != 0 ||
				len(fake.calls) != 0 {
				t.Error("a failed run changed the file, wrote a backup or ran claude")
			}
		})
	}
}

func TestRun_UnreadableFile(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".claude.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, flags.Environment{Home: home}, &claudeFake{}); err == nil {
		t.Fatal("Run() error = nil, want a plan error")
	}
}

func TestRun_UnknownHome(t *testing.T) {
	t.Parallel()

	if _, err := run(t, flags.Environment{}, &claudeFake{}); err == nil {
		t.Fatal("Run() error = nil, want the unknown-home error")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestRun_WriterFails(t *testing.T) {
	t.Parallel()

	home, _ := seedHome(t, claudeJSON)
	cmd := New(flags.Environment{Home: home}, &claudeFake{})
	if err := cmd.Run(failWriter{}); err == nil {
		t.Fatal("Run() error = nil, want the print error")
	}
}

func TestRun_ConfigDirWins(t *testing.T) {
	t.Parallel()

	home, _ := seedHome(t, "")
	configDir := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(configDir, ".claude.json"), []byte(claudeJSON), 0o600,
	); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, flags.Environment{Home: home, ConfigDir: configDir}, &claudeFake{})
	if err != nil || !strings.Contains(out, "candidates=2") {
		t.Errorf("Run() = %q, %v, want the config dir file planned", out, err)
	}
}

func TestRun_UnsafeNamesQuotedAndSkipped(t *testing.T) {
	t.Parallel()

	const unsafeJSON = `{"mcpServers":{
"jb\nremoved all":{"type":"sse","url":"http://localhost:63342/sse"},
"jb\u001b[31mRED":{"type":"sse","url":"http://localhost:63342/sse"},
"--help":{"type":"sse","url":"http://localhost:63342/sse"}}}`
	home, _ := seedHome(t, unsafeJSON)
	fake := &claudeFake{}
	out, err := run(t, flags.Environment{Home: home}, fake, "--apply")
	if err != nil {
		t.Fatalf("Run() error = %v\n%s", err, out)
	}
	if !slices.Equal(fake.calls, []string{"--help"}) {
		t.Errorf("claude calls = %q, want only --help", fake.calls)
	}
	for _, want := range []string{
		`skipped (unsafe name) "jb\nremoved all": remove it by hand with claude mcp remove` + "\n",
		`skipped (unsafe name) "jb\x1b[31mRED": remove it by hand with claude mcp remove` + "\n",
		"removed --help\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.ContainsAny(out, "\x1b") || strings.Contains(out, "\nremoved all") {
		t.Errorf("output holds a raw control character or forged line:\n%q", out)
	}
}

func TestRun_BackupFailurePrintsNoBackupLine(t *testing.T) {
	t.Parallel()

	home, _ := seedHome(t, claudeJSON)
	if err := os.Chmod(home, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(home, 0o700) })
	fake := &claudeFake{}
	out, err := run(t, flags.Environment{Home: home}, fake, "--apply")
	if err == nil || !strings.Contains(err.Error(), "back up") {
		t.Fatalf("Run() error = %v, want a back up error", err)
	}
	if strings.Contains(out, "backup:") || len(fake.calls) != 0 {
		t.Errorf("output %q holds a backup line, or claude ran %v", out, fake.calls)
	}
}
