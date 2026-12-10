package tools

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
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func seed(t *testing.T, home, project string) {
	t.Helper()

	turnLine := `{"type":"assistant","timestamp":"2026-12-01T10:00:00Z","message":{"id":"m1",` +
		`"usage":{"input_tokens":7,"output_tokens":3},"content":[{"type":"tool_use",` +
		`"name":"mcp__lific__get_issue","input":{}}]}}`

	dir := filepath.Join(home, ".claude", "projects", transcript.Encode(project), "s1", "subagents")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "a1.jsonl"),
		[]byte(turnLine+"\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	meta := `{"agentType":"scout"}`
	if err := os.WriteFile(filepath.Join(dir, "a1.meta.json"), []byte(meta), 0o600); err != nil {
		t.Fatalf("write meta: %v", err)
	}
}

func bound(t *testing.T, args ...string) *Command {
	t.Helper()

	cmd := &Command{}
	flagSet := flag.NewFlagSet("tools", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cmd
}

func TestCommand_ReportsDeclaredVersusCalled(t *testing.T) {
	t.Parallel()

	home, project := t.TempDir(), t.TempDir()
	seed(t, home, project)
	index := &knowledge.Index{
		Subagents: []knowledge.Subagent{{ID: "scout", MCP: []string{"gopls"}}},
	}
	var out bytes.Buffer
	cmd := bound(t, "--project", project)
	if err := cmd.Run(
		&out,
		Collaborators{Home: home, Index: index, Tracker: "lific"},
		[]string{"report"},
	); err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, want := range []string{
		"scout (1 turns)", "declared mcp:   gopls", "called mcp:     lific x1",
		"declared, never called: gopls", "called, not declared:   -",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func scoutIndex() *knowledge.Index {
	return &knowledge.Index{Subagents: []knowledge.Subagent{{ID: "scout", MCP: []string{"gopls"}}}}
}

func TestCommand_TrackerNameComesFromTheProjectConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		env     string
		wantRow string
	}{
		{"project config", "", "called, not declared:   -"},
		{"env overrides the config", "other", "called, not declared:   lific"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home, project := t.TempDir(), t.TempDir()
			seed(t, home, project)
			cfg := "version: 1\nmcp:\n  tracker: true\n  tracker_server: lific\n"
			if err := os.WriteFile(
				filepath.Join(project, ".pulsarules.yaml"),
				[]byte(cfg),
				0o600,
			); err != nil {
				t.Fatalf("write config: %v", err)
			}
			var out bytes.Buffer
			err := bound(t, "--project", project).Run(
				&out,
				Collaborators{Home: home, Index: scoutIndex(), Tracker: testCase.env},
				[]string{"report"},
			)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if !strings.Contains(out.String(), testCase.wantRow) {
				t.Errorf("output lacks %q:\n%s", testCase.wantRow, out.String())
			}
		})
	}
}

func TestCommand_RejectsBadUsage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
		flag []string
	}{
		{"no subcommand", nil, nil},
		{"unknown subcommand", []string{"list"}, nil},
		{"bad since", []string{"report"}, []string{"--since", "yesterday"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			err := bound(t, testCase.flag...).Run(
				&bytes.Buffer{}, Collaborators{Home: t.TempDir()}, testCase.args,
			)
			if !errors.Is(err, command.ErrUsage) {
				t.Errorf("err = %v, want usage error", err)
			}
		})
	}
}
