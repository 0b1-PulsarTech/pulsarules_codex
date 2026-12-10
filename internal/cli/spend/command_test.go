package spend

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

const turnLine = `{"type":"assistant","timestamp":"2026-12-01T10:00:00Z","message":{"id":"m1",` +
	`"usage":{"input_tokens":7,"output_tokens":3,"cache_read_input_tokens":0,` +
	`"cache_creation_input_tokens":0},"content":[{"type":"tool_use","name":"Bash",` +
	`"input":{"command":"TOPSECRET"}}]}}`

func seed(t *testing.T, home, project string) {
	t.Helper()

	dir := filepath.Join(home, ".claude", "projects", transcript.Encode(project))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "s1.jsonl"),
		[]byte(turnLine+"\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func bound(t *testing.T, args ...string) *Command {
	t.Helper()

	cmd := &Command{}
	flagSet := flag.NewFlagSet("spend", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cmd
}

func TestCommand_ReportsAggregatesWithoutContents(t *testing.T) {
	t.Parallel()

	home, project := t.TempDir(), t.TempDir()
	seed(t, home, project)
	var out bytes.Buffer
	cmd := bound(t, "--project", project, "--by", "tool")
	if err := cmd.Run(&out, Collaborators{Home: home}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "Bash") || !strings.Contains(text, "total=10") {
		t.Errorf("report = %q, want the Bash row with total=10", text)
	}
	if strings.Contains(text, "TOPSECRET") {
		t.Errorf("report leaked message content: %q", text)
	}
}

func TestCommand_HonorsConfigDir(t *testing.T) {
	t.Parallel()

	configDir, project := t.TempDir(), t.TempDir()
	dir := filepath.Join(configDir, "projects", transcript.Encode(project))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "s1.jsonl"),
		[]byte(turnLine+"\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out bytes.Buffer
	cmd := bound(t, "--project", project)
	if err := cmd.Run(&out, Collaborators{ConfigDir: configDir}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "s1") {
		t.Errorf("report = %q, want the session s1", out.String())
	}
}

func TestCommand_RejectsBadFlags(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
	}{
		{"by", []string{"--by", "model"}},
		{"since", []string{"--since", "yesterday"}},
		{"format", []string{"--format", "xml"}},
		{"top", []string{"--top", "-1"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := bound(t, testCase.args...).Run(&bytes.Buffer{}, Collaborators{Home: t.TempDir()})
			if !errors.Is(err, command.ErrUsage) {
				t.Errorf("Run() = %v, want a usage error", err)
			}
		})
	}
}

func TestCommand_NoTranscriptsFails(t *testing.T) {
	t.Parallel()

	err := bound(t, "--project", t.TempDir()).Run(&bytes.Buffer{}, Collaborators{Home: t.TempDir()})
	if err == nil || errors.Is(err, command.ErrUsage) {
		t.Errorf("Run() = %v, want a plain no-transcripts error", err)
	}
}

func TestCommand_ReportsSkippedLines(t *testing.T) {
	t.Parallel()

	home, project := t.TempDir(), t.TempDir()
	seed(t, home, project)
	file := filepath.Join(home, ".claude", "projects", transcript.Encode(project), "s1.jsonl")
	if err := os.WriteFile(file, []byte("{broken\n"+turnLine+"\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out, warn bytes.Buffer
	cmd := bound(t, "--project", project, "--format", "json")
	if err := cmd.Run(&out, Collaborators{Home: home, Err: &warn}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), `"skipped": 1`) ||
		!strings.Contains(warn.String(), "skipped 1") {
		t.Errorf("stdout = %q, stderr = %q, want skipped 1 in both", out.String(), warn.String())
	}
}
