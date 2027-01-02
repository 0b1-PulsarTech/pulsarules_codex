package linkagents

import (
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

func TestCommand_Run(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		args     []string
		claudeMD string
		want     []string
		isLinked bool
		wantErr  error
	}{
		{name: "a dry run writes nothing", want: []string{"candidates=1 applied=0", "state=link "}},
		{
			name: "apply links", args: []string{"--apply"}, isLinked: true,
			want: []string{"candidates=1 applied=1", "state=link "},
		},
		{
			name: "a CLAUDE.md in the worktree hides the link", args: []string{"--apply"},
			claudeMD: "own text\n", isLinked: true,
			want: []string{"applied=1", "state=hidden ", "CLAUDE.md"},
		},
		{
			name:    "both modes are a usage error",
			args:    []string{"--apply", "--dry-run"},
			wantErr: command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			main, tree := filepath.Join(root, "main"), filepath.Join(root, "tree")
			if err := os.Mkdir(main, 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			vcstest.Init(t, main)
			vcstest.Git(t, main, "commit", "-q", "--allow-empty", "-m", "base")
			writeFile(t, filepath.Join(main, "AGENTS.md"), "text\n")
			if _, err := gitexclude.Add(
				main,
				gitexclude.Plan{Targets: []string{"agents"}},
			); err != nil {
				t.Fatalf("exclude: %v", err)
			}
			vcstest.Git(t, main, "worktree", "add", "-q", "-b", "feat", tree)
			if testCase.claudeMD != "" {
				writeFile(t, filepath.Join(tree, "CLAUDE.md"), testCase.claudeMD)
			}

			cmd := &Command{}
			set := flag.NewFlagSet("link-agents", flag.ContinueOnError)
			cmd.Bind(set)
			if err := set.Parse(append([]string{"--project", main}, testCase.args...)); err != nil {
				t.Fatalf("parse: %v", err)
			}
			var out strings.Builder
			err := cmd.Run(&out, filepath.Join(root, "claude-home"))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			for _, part := range testCase.want {
				if !strings.Contains(out.String(), part) {
					t.Fatalf("output %q lacks %q", out.String(), part)
				}
			}
			_, statErr := os.Lstat(filepath.Join(tree, "AGENTS.md"))
			if isLinked := statErr == nil; isLinked != testCase.isLinked {
				t.Fatalf("linked = %v, want %v", isLinked, testCase.isLinked)
			}
		})
	}
}

func TestCommand_RunOutsideARepository(t *testing.T) {
	t.Parallel()

	cmd := &Command{}
	set := flag.NewFlagSet("link-agents", flag.ContinueOnError)
	cmd.Bind(set)
	if err := set.Parse([]string{"--project", t.TempDir()}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := cmd.Run(io.Discard, t.TempDir()); err == nil {
		t.Fatal("Run = nil, want an error")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
}
