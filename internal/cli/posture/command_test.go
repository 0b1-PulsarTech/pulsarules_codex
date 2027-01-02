package posture

import (
	"bytes"
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
)

const text = "Measure first.\n"

func run(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()
	cmd := &Command{}
	set := flag.NewFlagSet("posture", flag.ContinueOnError)
	cmd.Bind(set)
	if err := set.Parse(args); err != nil {
		t.Fatalf("parse flags: %v", err)
	}
	var out bytes.Buffer
	err := cmd.Run(&out, Collaborators{
		Scope:     flags.Scope{Home: root},
		Templates: fstest.MapFS{"hooks/posture.txt": {Data: []byte(text)}},
	})
	return out.String(), err
}

func homeWith(t *testing.T, dirs ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o750); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	return root
}

func TestCommand_Run(t *testing.T) {
	t.Parallel()

	const own = ".claude/rules/pulsarules-posture.md"
	testCases := []struct {
		name      string
		dirs      []string
		args      []string
		wantHead  string
		wantFiles []string
		wantErr   error
	}{
		{
			name:     "the plan writes nothing",
			dirs:     []string{".claude"},
			wantHead: "candidates=1 applied=0",
		},
		{
			name:      "only the agents with a folder",
			dirs:      []string{".claude"},
			args:      []string{"--apply"},
			wantHead:  "candidates=1 applied=1",
			wantFiles: []string{own},
		},
		{
			name:     "a named agent with no folder yet",
			args:     []string{"--target", "codex, antigravity", "--apply"},
			wantHead: "candidates=2 applied=2",
			wantFiles: []string{
				".codex/AGENTS.md", ".gemini/config/rules/pulsarules-posture.md",
			},
		},
		{
			name:     "openCode under the default config folder",
			dirs:     []string{".config/opencode"},
			args:     []string{"--apply"},
			wantHead: "candidates=2 applied=2",
			wantFiles: []string{
				".config/opencode/opencode.json", ".config/opencode/pulsarules-posture.md",
			},
		},
		{
			name:    "an unknown agent",
			args:    []string{"--target", "cursor"},
			wantErr: command.ErrUsage,
		},
		{
			name:    "apply with dry run",
			args:    []string{"--apply", "--dry-run"},
			wantErr: command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := homeWith(t, testCase.dirs...)
			out, err := run(t, root, testCase.args...)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if head, _, _ := strings.Cut(out, "\n"); head != testCase.wantHead {
				t.Errorf("head = %q, want %q", head, testCase.wantHead)
			}
			if written := filesIn(t, root); len(written) != len(testCase.wantFiles) {
				t.Errorf("files = %q, want %q", written, testCase.wantFiles)
			}
			for _, name := range testCase.wantFiles {
				if _, err = os.Stat(filepath.Join(root, name)); err != nil {
					t.Errorf("stat %s: %v", name, err)
				}
			}
		})
	}
}

func filesIn(t *testing.T, root string) []string {
	t.Helper()
	var found []string
	err := fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			found = append(found, path)
		}
		return err
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return found
}

func TestCommand_RunRemoveAndBlocked(t *testing.T) {
	t.Parallel()

	root := homeWith(t, ".codex")
	if _, err := run(t, root, "--apply"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if _, err := run(t, root, "--remove", "--apply"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if left := filesIn(t, root); len(left) != 0 {
		t.Errorf("files = %q, want none", left)
	}
	override := filepath.Join(root, ".codex", "AGENTS.override.md")
	if err := os.WriteFile(override, []byte("other\n"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := run(t, root); err != nil {
		t.Errorf("plan err = %v, want none", err)
	}
	out, err := run(t, root, "--apply")
	if !errors.Is(err, command.ErrFindings) || !strings.Contains(out, "host=codex action=blocked") {
		t.Errorf("apply = %q, %v, want the blocked step and findings", out, err)
	}
}
