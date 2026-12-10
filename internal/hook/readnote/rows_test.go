package readnote

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type fakeInput struct{ req Request }

func (fakeInput) Agent() string { return "" }

func writeSource(t *testing.T, dir, name string) string {
	t.Helper()
	full := filepath.Join(dir, name)
	body := "package acme\n" + strings.Repeat("var _ = 1\n", 399)
	if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return full
}

func specFor(t *testing.T, server string, hasCLI bool) Spec[fakeInput] {
	t.Helper()
	return Spec[fakeInput]{
		Texts:   templates.New(os.DirFS("../../../knowledge/templates")),
		Server:  server,
		HasCLI:  func() bool { return hasCLI },
		Log:     eventlog.Log{Dir: t.TempDir()},
		Request: func(in fakeInput) Request { return in.req },
		Session: func(fakeInput) string { return "s1" },
	}
}

func TestRows_Text(t *testing.T) {
	t.Parallel()

	const worktree = "gitdir: /repo/.git/worktrees/wt\n"
	testCases := []struct {
		name     string
		file     string
		git      string
		server   string
		hasCLI   bool
		contains []string
		lacks    []string
	}{
		{
			name: "a path with a space is quoted", file: "my file.go",
			contains: []string{"sed -n 1,120p '", "my file.go'"},
		},
		{
			name: "the wired server names the tools", file: "big.go", server: "nav",
			contains: []string{"`mcp__nav__go_file_context`", "select:mcp__nav__go_file_context"},
			lacks:    []string{"mcp__gopls__"},
		},
		{
			name: "no wired server drops the MCP sentence", file: "big.go",
			lacks: []string{"mcp__", "ToolSearch", "gopls symbols"},
		},
		{
			name: "a linked worktree suggests the CLI", file: "big.go", git: worktree,
			server: "nav", hasCLI: true, contains: []string{"gopls symbols ", "linked worktree"},
			lacks: []string{"mcp__nav__"},
		},
		{
			name: "a linked worktree without the CLI suggests nothing", file: "big.go",
			git: worktree, server: "nav", lacks: []string{"gopls symbols", "mcp__nav__"},
		},
		{
			name: "a submodule is not a worktree", file: "big.go", server: "nav", hasCLI: true,
			git:      "gitdir: /repo/.git/modules/sub\n",
			contains: []string{"mcp__nav__go_file_context"},
			lacks:    []string{"linked worktree", "gopls symbols"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if testCase.git != "" {
				marker := filepath.Join(dir, ".git")
				if err := os.WriteFile(marker, []byte(testCase.git), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			file := writeSource(t, dir, testCase.file)
			spec := specFor(t, testCase.server, testCase.hasCLI)
			rows := Rows(spec)
			in := fakeInput{req: Request{Tool: "Read", Path: file}}
			emission, err := rows[0].Produce(in)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range testCase.contains {
				if !strings.Contains(emission.Text, want) {
					t.Errorf("text lacks %q: %s", want, emission.Text)
				}
			}
			for _, bad := range testCase.lacks {
				if strings.Contains(emission.Text, bad) {
					t.Errorf("text has %q: %s", bad, emission.Text)
				}
			}
		})
	}
}

func TestRows_Event(t *testing.T) {
	t.Parallel()

	file := writeSource(t, t.TempDir(), "big.go")
	spec := specFor(t, "", false)
	in := fakeInput{req: Request{Tool: "Bash", Command: "cat " + file}}
	if _, err := Rows(spec)[0].Produce(in); err != nil {
		t.Fatal(err)
	}
	want := eventlog.Event{
		Kind: eventlog.KindWholeRead, Language: "go", Lines: 400, Reason: "deny",
		Tool: "Bash", Key: eventlog.Key(file),
	}
	if got := spec.Log.Read("s1", ""); !slices.Equal(got, []eventlog.Event{want}) {
		t.Fatalf("events = %+v, want %+v", got, want)
	}
}
