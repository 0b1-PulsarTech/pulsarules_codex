package gitexclude

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestAddPaths(t *testing.T) {
	t.Parallel()

	const wholesale = "# pulsarules_cli\n/.claude/\n# end pulsarules_cli\n"
	testCases := []struct {
		name     string
		existing string
		sub      string
		entries  []string
		want     []string
	}{
		{
			"anchored entries", "", ".claude",
			[]string{"/bin/", "/hooks/"},
			[]string{"/.claude/bin/", "/.claude/hooks/"},
		},
		{
			"plain name and self ignore", "", ".claude/skills/acme",
			[]string{"SKILL.md", ".gitignore"},
			[]string{"/.claude/skills/acme/SKILL.md"},
		},
		{
			"covered by a wholesale parent",
			wholesale,
			".claude",
			[]string{"/bin/"},
			[]string{"/.claude/"},
		},
		{
			"keeps the old block", wholesale, ".opencode",
			[]string{"/bin/"},
			[]string{"/.claude/", "/.opencode/bin/"},
		},
		{"repo root", "", "", []string{".mcp.json"}, []string{"/.mcp.json"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir, exclude := initRepo(t)
			if err := os.WriteFile(exclude, []byte(testCase.existing), 0o600); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, testCase.sub)
			for range 2 {
				if err := AddPaths(target, testCase.entries...); err != nil {
					t.Fatalf("AddPaths: %v", err)
				}
			}
			got := blockEntries(readExclude(t, exclude))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("block = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAddPaths_OutsideARepoIsANoOp(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "missing", "deeper")
	if err := AddPaths(dir, "/bin/"); err != nil {
		t.Fatalf("AddPaths: %v", err)
	}
}

func TestAddPaths_ReadFailure(t *testing.T) {
	t.Parallel()

	dir, exclude := initRepo(t)
	replaceWithDir(t, exclude)
	if err := AddPaths(filepath.Join(dir, ".claude"), "/bin/"); err == nil {
		t.Fatal("AddPaths succeeded over a directory named exclude")
	}
}

func TestAdd_DropsLinesTheWholesaleEntryCovers(t *testing.T) {
	t.Parallel()

	dir, exclude := initRepo(t)
	if err := AddPaths(filepath.Join(dir, ".claude"), "/bin/"); err != nil {
		t.Fatal(err)
	}
	if _, err := Add(dir, Plan{Targets: []string{"claude"}, NoMCP: true}); err != nil {
		t.Fatal(err)
	}
	want := append([]string{"/.claude/", "/AGENTS.md"}, copyLines("AGENTS.md")...)
	if got := blockEntries(readExclude(t, exclude)); !slices.Equal(got, want) {
		t.Fatalf("block = %v, want %v", got, want)
	}
}

func TestAddPaths_EscapesGitPatternCharacters(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		sub   string
		entry string
		file  string
	}{
		{"brackets and a space", "sub dir[1]", "/bin/", "sub dir[1]/bin/x"},
		{"star", "a*b", "/bin/", "a*b/bin/x"},
		{"question mark", "q?", "/bin/", "q?/bin/x"},
		{"leading bang", "!bang", "/bin/", "!bang/bin/x"},
		{"leading hash", "#hash", "/bin/", "#hash/bin/x"},
		{"backslash", `back\slash`, "/bin/", `back\slash/bin/x`},
		{"trailing space in a name", "", "odd ", "odd "},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir, exclude := initRepo(t)
			target := filepath.Join(dir, testCase.sub)
			file := filepath.Join(dir, testCase.file)
			if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := AddPaths(target, testCase.entry); err != nil {
				t.Fatalf("AddPaths: %v", err)
			}
			vcstest.Git(t, dir, "check-ignore", "-q", "--no-index", testCase.file)
			if _, err := Remove(dir); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if got := blockEntries(readExclude(t, exclude)); len(got) == 0 {
				t.Fatalf("Remove dropped lines whose paths still exist: %v", got)
			}
		})
	}
}

func TestDropPaths(t *testing.T) {
	t.Parallel()

	dir, exclude := initRepo(t)
	existing := "# pulsarules_cli\n/.claude/\n/.mcp.json\n# end pulsarules_cli\n"
	if err := os.WriteFile(exclude, []byte(existing), 0o600); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := DropPaths(dir, ".mcp.json"); err != nil {
			t.Fatalf("DropPaths: %v", err)
		}
	}

	want := []string{"/.claude/"}
	if got := blockEntries(readExclude(t, exclude)); !slices.Equal(got, want) {
		t.Fatalf("block = %v, want %v", got, want)
	}
}

func TestAgentFiles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		exclude string
		want    []string
	}{
		{name: "no exclude file"},
		{name: "a line of the user's own is not ours", exclude: "/AGENTS.md\n"},
		{
			name: "the root and a subfolder, other entries skipped",
			exclude: "# pulsarules_cli\n/.claude/\n/AGENTS.md\n/apps/web/AGENTS.md\n" +
				"/MY-AGENTS.md\n# end pulsarules_cli\n",
			want: []string{"AGENTS.md", "apps/web/AGENTS.md"},
		},
		{
			name:    "an escaped folder name comes back literal",
			exclude: "# pulsarules_cli\r\n/a\\[1]/AGENTS.md\r\n# end pulsarules_cli\r\n",
			want:    []string{"a[1]/AGENTS.md"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			vcstest.Init(t, dir)
			if testCase.exclude != "" {
				path := filepath.Join(dir, ".git", "info", "exclude")
				if err := os.WriteFile(path, []byte(testCase.exclude), 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			got, err := AgentFiles(dir)
			if err != nil {
				t.Fatalf("AgentFiles: %v", err)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("AgentFiles = %q, want %q", got, testCase.want)
			}
		})
	}
}
