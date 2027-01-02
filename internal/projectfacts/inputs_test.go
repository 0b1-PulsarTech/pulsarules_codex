package projectfacts

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type fakeRepo struct{ top string }

func (repo fakeRepo) Root() string { return repo.top }

func (repo fakeRepo) ListFiles() ([]string, error) { return []string{"go.mod"}, nil }

func (repo fakeRepo) AbsentFiles() ([]string, error) { return nil, nil }

func opens(top string) func(string) (Repository, error) {
	return func(string) (Repository, error) { return fakeRepo{top: top}, nil }
}

func TestInputsFor_Paths(t *testing.T) {
	t.Parallel()

	const root, home = "/work/proj", "/home/user"
	testCases := []struct {
		name       string
		env        Env
		wantSkills []string
		wantMCP    []string
		wantCodex  []string
	}{
		{
			name: "home defaults",
			env:  Env{Home: home},
			wantSkills: []string{
				"/work/proj/.claude/skills", "/work/proj/.agents/skills",
				"/work/proj/.opencode/skills", "/home/user/.claude/skills",
				"/home/user/.agents/skills", "/home/user/.opencode/skills",
			},
			wantMCP:   []string{"/work/proj/.mcp.json", "/home/user/.claude.json"},
			wantCodex: []string{"/work/proj/.codex", "/home/user/.codex"},
		},
		{
			name: "host config dirs win over home",
			env:  Env{Home: home, ClaudeConfigDir: "/cfg/claude", CodexHome: "/cfg/codex"},
			wantSkills: []string{
				"/work/proj/.claude/skills", "/work/proj/.agents/skills",
				"/work/proj/.opencode/skills", "/cfg/claude/skills",
				"/home/user/.agents/skills", "/home/user/.opencode/skills",
			},
			wantMCP:   []string{"/work/proj/.mcp.json", "/cfg/claude/.claude.json"},
			wantCodex: []string{"/work/proj/.codex", "/cfg/codex"},
		},
		{
			name: "the skills override is a path list that replaces the defaults",
			env: Env{
				Home: home,
				SkillsDir: "/a/skills" + string(
					os.PathListSeparator,
				) + "" + string(
					os.PathListSeparator,
				) + "/b/skills",
			},
			wantSkills: []string{"/a/skills", "/b/skills"},
			wantMCP:    []string{"/work/proj/.mcp.json", "/home/user/.claude.json"},
			wantCodex:  []string{"/work/proj/.codex", "/home/user/.codex"},
		},
		{
			name: "no home keeps only the project sources",
			env:  Env{},
			wantSkills: []string{
				"/work/proj/.claude/skills",
				"/work/proj/.agents/skills",
				"/work/proj/.opencode/skills",
			},
			wantMCP:   []string{"/work/proj/.mcp.json"},
			wantCodex: []string{"/work/proj/.codex"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := InputsFor(filepath.FromSlash(root), testCase.env)
			for _, check := range []struct {
				label     string
				got, want []string
			}{
				{"SkillsDirs", got.SkillsDirs, testCase.wantSkills},
				{"MCPFiles", got.MCPFiles, testCase.wantMCP},
				{"CodexDirs", got.CodexDirs, testCase.wantCodex},
			} {
				if !slices.Equal(slashed(check.got), check.want) {
					t.Errorf("%s = %v, want %v", check.label, check.got, check.want)
				}
			}
		})
	}
}

func slashed(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, path := range paths {
		out = append(out, filepath.ToSlash(path))
	}
	return out
}

func TestInputsFor_ListerOnlyAtTheGitTop(t *testing.T) {
	t.Parallel()

	top := t.TempDir()
	below := filepath.Join(top, "pkg")
	if err := os.MkdirAll(below, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	failing := func(string) (Repository, error) { return nil, errors.New("not a repository") }
	testCases := []struct {
		name string
		root string
		open func(string) (Repository, error)
		want bool
	}{
		{name: "at the top", root: top, open: opens(top), want: true},
		{name: "below the top", root: below, open: opens(top), want: false},
		{name: "not a repository", root: top, open: failing, want: false},
		{name: "no opener", root: top, open: nil, want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := InputsFor(testCase.root, Env{OpenRepo: testCase.open})
			if (got.Lister != nil) != testCase.want {
				t.Errorf("Lister set = %v, want %v", got.Lister != nil, testCase.want)
			}
		})
	}
}
