package spend

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

func seedCost(t *testing.T, home, project string) {
	t.Helper()

	const costLines = `{"type":"assistant","timestamp":"2026-12-01T10:00:00Z","message":{"id":"m1",` +
		`"model":"acme-model","usage":{"input_tokens":1000000,"output_tokens":0},` +
		`"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"grep -rn x ."}}]}}` + "\n" +
		`{"type":"user","timestamp":"2026-12-01T10:00:01Z","message":{"content":[` +
		`{"type":"tool_result","tool_use_id":"t1","content":"12345"}]}}` + "\n"

	dir := filepath.Join(home, ".claude", "projects", transcript.Encode(project))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(costLines), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestCommand_ByCommandShowsResultBytes(t *testing.T) {
	t.Parallel()

	home, project := t.TempDir(), t.TempDir()
	seedCost(t, home, project)
	var out bytes.Buffer
	cmd := bound(t, "--project", project, "--by", "command")
	if err := cmd.Run(&out, Collaborators{Home: home}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "grep") || !strings.Contains(out.String(), "res=5") {
		t.Fatalf("output lacks the grep row with res=5:\n%s", out.String())
	}
}

func TestCommand_CostUsesTheUserConfigRates(t *testing.T) {
	t.Parallel()

	home, project, userConfig := t.TempDir(), t.TempDir(), t.TempDir()
	seedCost(t, home, project)
	file := filepath.Join(userConfig, "pulsarules", "pulsarules.yaml")
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		file,
		[]byte("version: 1\nspend:\n  rates:\n    acme-model:\n      input: 3\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out bytes.Buffer
	cmd := bound(t, "--project", project, "--by", "agent", "--cost")
	if err := cmd.Run(&out, Collaborators{Home: home, UserConfigDir: userConfig}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "cost=$3.00 (100.0%)") {
		t.Fatalf("output lacks the priced row:\n%s", out.String())
	}
}

func TestCommand_RejectsAllProjectsWithoutCompliance(t *testing.T) {
	t.Parallel()

	cmd := bound(t, "--all-projects")
	if err := cmd.Run(&bytes.Buffer{}, Collaborators{Home: t.TempDir()}); err == nil {
		t.Fatal("Run: want a usage error")
	}
}

func TestCommand_ComplianceReportsPerAgent(t *testing.T) {
	t.Parallel()

	home, project := t.TempDir(), t.TempDir()
	seedCost(t, home, project)
	var out bytes.Buffer
	cmd := bound(t, "--project", project, "--compliance")
	if err := cmd.Run(&out, Collaborators{Home: home, StateDir: t.TempDir()}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "whole-read events with no matching call: 0") {
		t.Fatalf("output lacks the footer:\n%s", out.String())
	}
}

func TestCommand_ComplianceRejectsTheFlagsItIgnores(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
	}{
		{"by", []string{"--by", "agent"}},
		{"by with the default value", []string{"--by", "session"}},
		{"cost", []string{"--cost"}},
		{"top", []string{"--top", "5"}},
		{"json", []string{"--format", "json"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			args := append([]string{"--project", t.TempDir(), "--compliance"}, testCase.args...)
			err := bound(t, args...).Run(&bytes.Buffer{}, Collaborators{Home: t.TempDir()})
			if !errors.Is(err, command.ErrUsage) {
				t.Fatalf("Run error = %v, want a usage error", err)
			}
		})
	}
}
