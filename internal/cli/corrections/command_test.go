package corrections

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/correction"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

func userLine(session, day, text string) string {
	quoted, _ := json.Marshal(text)
	return `{"type":"user","sessionId":"` + session + `","timestamp":"` + day +
		`T10:00:00Z","message":{"content":` + string(quoted) + `}}`
}

func seedProject(t *testing.T, home, project string, lines ...string) {
	t.Helper()

	dir := filepath.Join(home, ".claude", "projects", transcript.Encode(project))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	body := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "one.jsonl"), []byte(body), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func bound(t *testing.T, args ...string) *Command {
	t.Helper()

	cmd := &Command{}
	flagSet := flag.NewFlagSet("corrections", flag.ContinueOnError)
	cmd.Bind(flagSet)
	if err := flagSet.Parse(args); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cmd
}

func snapshot(t *testing.T, root string) []string {
	t.Helper()

	var names []string
	walkErr := filepath.WalkDir(root, func(path string, _ os.DirEntry, err error) error {
		names = append(names, path)
		return err
	})
	if walkErr != nil {
		t.Fatalf("walk: %v", walkErr)
	}
	return names
}

func TestCommand_Run(t *testing.T) {
	t.Parallel()

	project := "/work/acme/app"
	lines := []string{
		userLine("sess-aaaa", "2026-11-01", "never add a doc-comment above the function"),
		userLine("sess-bbbb", "2026-11-02", "stop adding the doc-comment above a function"),
		userLine("sess-bbbb", "2026-11-03", "please add a flag"),
	}
	known := []correction.Known{{ID: "doc-comment", Kind: correction.KindAnalyzer}}
	testCases := []struct {
		name    string
		args    []string
		include []string
		exclude []string
	}{
		{
			name: "text with excerpts",
			args: []string{"--project", project},
			include: []string{
				"scanned=3 found=2 clusters=1",
				"analyzer doc-comment",
				"excerpt:",
				"user text",
			},
		},
		{
			name:    "text without excerpts",
			args:    []string{"--project", project, "--no-excerpts"},
			include: []string{"scanned=3 found=2 clusters=1", "analyzer doc-comment"},
			exclude: []string{"excerpt:", "above the function", "user text"},
		},
		{
			name:    "json",
			args:    []string{"--project", project, "--format", "json", "--no-excerpts"},
			include: []string{`"scanned": 3`, `"id": "doc-comment"`},
			exclude: []string{"excerpts"},
		},
		{
			name:    "since drops the first day",
			args:    []string{"--project", project, "--since", "2026-11-02", "--min-count", "1"},
			include: []string{"scanned=2 found=1 clusters=1"},
		},
		{
			name:    "min count filters the cluster",
			args:    []string{"--project", project, "--min-count", "3"},
			include: []string{"scanned=3 found=2 clusters=0"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			seedProject(t, home, project, lines...)
			before := snapshot(t, home)
			var out bytes.Buffer

			err := bound(t, testCase.args...).Run(&out, Collaborators{Home: home, Known: known})
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			for _, want := range testCase.include {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output lacks %q:\n%s", want, out.String())
				}
			}
			for _, unwanted := range testCase.exclude {
				if strings.Contains(out.String(), unwanted) {
					t.Errorf("output has %q:\n%s", unwanted, out.String())
				}
			}
			if after := snapshot(t, home); !slices.Equal(before, after) {
				t.Errorf("the command wrote files: %v -> %v", before, after)
			}
		})
	}
}

func TestCommand_Run_Errors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		args      []string
		wantUsage bool
	}{
		{"bad format", []string{"--project", "/work/acme/app", "--format", "xml"}, true},
		{"bad since", []string{"--project", "/work/acme/app", "--since", "yesterday"}, true},
		{"bad min count", []string{"--project", "/work/acme/app", "--min-count", "0"}, true},
		{"bad threshold", []string{"--project", "/work/acme/app", "--threshold", "1.5"}, true},
		{"no transcripts for the project", []string{"--project", "/work/acme/other"}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			var out bytes.Buffer

			err := bound(t, testCase.args...).Run(&out, Collaborators{Home: home})

			if err == nil {
				t.Fatal("Run returned nil")
			}
			if got := errors.Is(err, command.ErrUsage); got != testCase.wantUsage {
				t.Fatalf("errors.Is(ErrUsage) = %v, want %v (%v)", got, testCase.wantUsage, err)
			}
			if out.Len() != 0 {
				t.Errorf("output on failure: %q", out.String())
			}
		})
	}
}
