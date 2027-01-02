package gitexclude

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type mergeStep struct {
	base    string
	targets []string
}

func TestExcludeAgentFilesMerges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		steps []mergeStep
		want  []string
	}{
		{
			name:  "second target keeps the first",
			steps: []mergeStep{{"", []string{"claude"}}, {"", []string{"cursor"}}},
			want: slices.Concat(
				[]string{"/.claude/", "/AGENTS.md"}, copyLines("AGENTS.md"),
				[]string{"/.mcp.json"}, copyLines(".mcp.json"), []string{"/.cursor/"},
			),
		},
		{
			name:  "root install keeps a subdirectory install",
			steps: []mergeStep{{"sub", []string{"claude"}}, {"", []string{"agents"}}},
			want: slices.Concat(
				[]string{"/sub/.claude/", "/sub/AGENTS.md"}, copyLines("sub/AGENTS.md"),
				[]string{"/sub/.mcp.json"}, copyLines("sub/.mcp.json"),
				[]string{"/AGENTS.md"}, copyLines("AGENTS.md"),
			),
		},
		{
			name:  "order is kept and duplicates removed",
			steps: []mergeStep{{"", []string{"cursor"}}, {"", []string{"agents", "cursor"}}},
			want:  append([]string{"/.cursor/", "/AGENTS.md"}, copyLines("AGENTS.md")...),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			vcstest.Git(t, dir, "init", "-q")
			if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o750); err != nil {
				t.Fatal(err)
			}
			for _, step := range testCase.steps {
				base := filepath.Join(dir, step.base)
				plan := Plan{Targets: step.targets}
				if _, err := Add(base, plan); err != nil {
					t.Fatal(err)
				}
			}
			exclude := filepath.Join(dir, ".git", "info", "exclude")
			first := readExclude(t, exclude)
			last := testCase.steps[len(testCase.steps)-1]
			lastBase, lastPlan := filepath.Join(dir, last.base), Plan{Targets: last.targets}
			if _, err := Add(lastBase, lastPlan); err != nil {
				t.Fatal(err)
			}
			if again := readExclude(t, exclude); again != first {
				t.Errorf("rerun changed the file:\n%s\n---\n%s", first, again)
			}
			block := excludeBegin + "\n" + strings.Join(
				testCase.want,
				"\n",
			) + "\n" + excludeEnd + "\n"
			if !strings.HasSuffix(first, block) {
				t.Errorf("block = \n%s\nwant suffix\n%s", first, block)
			}
		})
	}
}

func TestExcludeAgentFilesCRLF(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	vcstest.Git(t, dir, "init", "-q")
	exclude := filepath.Join(dir, ".git", "info", "exclude")
	old := "head\r\n# pulsarules_cli\r\n/old\r\n# end pulsarules_cli\r\nuser\r\n"
	if err := os.WriteFile(exclude, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Add(dir, Plan{Targets: []string{"cursor"}}); err != nil {
		t.Fatal(err)
	}
	got := readExclude(t, exclude)
	if count := strings.Count(got, excludeBegin); count != 1 {
		t.Errorf("block appears %d times, want once:\n%q", count, got)
	}
	headAt, blockAt, userAt := strings.Index(got, "head"), strings.Index(got, excludeBegin),
		strings.Index(got, "user")
	if headAt >= blockAt || blockAt >= userAt {
		t.Errorf("block not replaced in place:\n%q", got)
	}
	for _, want := range []string{"/old", "/.cursor/"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%q", want, got)
		}
	}
}

func TestRemove(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		existing string
		notRepo  bool
		want     string
	}{
		{
			name:     "block removed, user lines kept",
			existing: "a\n" + excludeBegin + "\n/x\n" + excludeEnd + "\nb\n",
			want:     "a\nb\n",
		},
		{name: "no block leaves the file", existing: "a\n", want: "a\n"},
		{name: "no file", want: ""},
		{name: "not a repository", notRepo: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if !testCase.notRepo {
				vcstest.Git(t, dir, "init", "-q")
			}
			exclude := filepath.Join(dir, ".git", "info", "exclude")
			if testCase.existing != "" {
				if err := os.WriteFile(exclude, []byte(testCase.existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Remove(dir); err != nil {
				t.Fatalf("Remove() error = %v", err)
			}
			if got := readExclude(t, exclude); testCase.want != "" && got != testCase.want {
				t.Errorf("exclude = %q, want %q", got, testCase.want)
			}
		})
	}
}
