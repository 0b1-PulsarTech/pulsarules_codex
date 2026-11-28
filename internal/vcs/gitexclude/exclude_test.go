package gitexclude

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func readExclude(t *testing.T, path string) string {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read exclude: %v", err)
	}
	return string(raw)
}

type excludeCase struct {
	name     string
	Targets  []string
	NoMCP    bool
	config   string
	existing string
	notRepo  bool
	want     []string
	absent   []string
}

func excludeCases() []excludeCase {
	return []excludeCase{
		{
			name:    "claude target",
			Targets: []string{"claude"},
			want: []string{
				"# pulsarules_cli",
				"/.claude/",
				"/AGENTS.md",
				"/.mcp.json",
				"# end pulsarules_cli",
			},
		},
		{
			name: "no mcp drops the mcp file", Targets: []string{"claude"}, NoMCP: true,
			want: []string{"/.claude/"}, absent: []string{".mcp.json"},
		},
		{
			name:    "several targets without duplicates",
			Targets: []string{"claude", "codex", "opencode", "cursor"},
			want: []string{
				"/.codex/",
				"/.agents/",
				"/.opencode/",
				"/opencode.json",
				"/.cursor/",
			},
		},
		{
			name: "unknown target adds nothing", Targets: []string{"nope"},
			absent: []string{"pulsarules_cli"},
		},
		{
			name: "keeps existing lines", Targets: []string{"claude"}, existing: "*.log\n",
			want: []string{"*.log", "/.claude/"},
		},
		{
			name:    "allow list skips a path",
			Targets: []string{"claude"},
			config:  "analyzers:\n  agent-tooling-files:\n    params:\n      allow:\n        - AGENTS.md\n",
			want:    []string{"/.claude/"},
			absent:  []string{"/AGENTS.md"},
		},
		{
			name:    "allow glob under a directory skips the directory",
			Targets: []string{"claude"},
			config:  "analyzers:\n  agent-tooling-files:\n    params:\n      allow:\n        - .claude/**\n",
			want:    []string{"/AGENTS.md"},
			absent:  []string{"/.claude/"},
		},
		{name: "not a git repository", Targets: []string{"claude"}, notRepo: true},
	}
}

func (testCase excludeCase) seed(t *testing.T, dir string) {
	t.Helper()

	if !testCase.notRepo {
		runGit(t, dir, "init", "-q")
	}
	files := map[string]string{
		filepath.Join(dir, ".git", "info", "exclude"): testCase.existing,
		filepath.Join(dir, ".pulsarules.yaml"):        testCase.config,
	}
	for path, content := range files {
		if content == "" {
			continue
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func (testCase excludeCase) check(t *testing.T, got string) {
	t.Helper()

	for _, want := range testCase.want {
		if count := strings.Count(got, want); count != 1 {
			t.Errorf("exclude has %q %d times, want once:\n%s", want, count, got)
		}
	}
	for _, absent := range testCase.absent {
		if strings.Contains(got, absent) {
			t.Errorf("exclude contains %q:\n%s", absent, got)
		}
	}
	if testCase.notRepo && got != "" {
		t.Errorf("wrote an exclude outside a repository:\n%s", got)
	}
}

func TestExcludeAgentFiles(t *testing.T) {
	t.Parallel()

	testCases := excludeCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			testCase.seed(t, dir)
			plan := Plan{Targets: testCase.Targets, NoMCP: testCase.NoMCP}
			for range 2 {
				if _, err := Add(dir, plan); err != nil {
					t.Fatalf("Add() error = %v", err)
				}
			}
			testCase.check(t, readExclude(t, filepath.Join(dir, ".git", "info", "exclude")))
		})
	}
}

func TestExcludeAgentFilesSubdirAndWorktree(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(
		t,
		dir,
		"-c",
		"user.name=t",
		"-c",
		"user.email=t@example.test",
		"commit",
		"-q",
		"--allow-empty",
		"-m",
		"x",
	)
	work := filepath.Join(dir, "wt")
	runGit(t, dir, "worktree", "add", "-q", work)
	sub := filepath.Join(work, "pkg")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Add(sub, Plan{Targets: []string{"cursor"}}); err != nil {
		t.Fatal(err)
	}
	got := readExclude(t, filepath.Join(dir, ".git", "info", "exclude"))
	if !strings.Contains(got, "/pkg/.cursor/") {
		t.Errorf("worktree subdir entry missing:\n%s", got)
	}
}

func TestAllowGlobs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		missing bool
		want    int
	}{
		{name: "missing file", missing: true},
		{name: "invalid yaml", content: "analyzers: [\n"},
		{name: "no allow param", content: "version: 1\n"},
		{name: "bad glob is dropped", content: allowYAML("[bad", "ok/**"), want: 1},
		{name: "two globs", content: allowYAML("a/**", "b.md"), want: 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if !testCase.missing {
				path := filepath.Join(dir, ".pulsarules.yaml")
				if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := len(allowGlobs(dir)); got != testCase.want {
				t.Errorf("allowGlobs() = %d patterns, want %d", got, testCase.want)
			}
		})
	}
}

func allowYAML(globs ...string) string {
	out := "analyzers:\n  agent-tooling-files:\n    params:\n      allow:\n"
	for _, source := range globs {
		out += "        - \"" + source + "\"\n"
	}
	return out
}

func TestPermitted(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, ".pulsarules.yaml")
	if err := os.WriteFile(path, []byte(allowYAML(".claude/**", "AGENTS.md")), 0o600); err != nil {
		t.Fatal(err)
	}
	allow := allowGlobs(dir)
	testCases := []struct {
		rel  string
		want bool
	}{{".claude", true}, {"AGENTS.md", true}, {"sub/AGENTS.md", false}, {".codex", false}}
	for _, testCase := range testCases {
		if got := permitted(allow, testCase.rel); got != testCase.want {
			t.Errorf("permitted(%q) = %v, want %v", testCase.rel, got, testCase.want)
		}
	}
}

func initRepo(t *testing.T) (dir, exclude string) {
	t.Helper()

	dir = t.TempDir()
	runGit(t, dir, "init", "-q")
	return dir, filepath.Join(dir, ".git", "info", "exclude")
}

func replaceWithDir(t *testing.T, path string) {
	t.Helper()

	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(path, 0o750); err != nil {
		t.Fatal(err)
	}
}

func TestExcludeAgentFilesFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		root    bool
		arrange func(t *testing.T, dir, exclude string)
		wantErr string
	}{
		{
			name: "exclude path is a directory",
			arrange: func(t *testing.T, _, exclude string) {
				t.Helper()
				replaceWithDir(t, exclude)
			},
			wantErr: "read ",
		},
		{
			name: "info dir cannot be created",
			root: true,
			arrange: func(t *testing.T, dir, exclude string) {
				t.Helper()
				if err := os.RemoveAll(filepath.Dir(exclude)); err != nil {
					t.Fatal(err)
				}
				gitDir := filepath.Join(dir, ".git")
				if err := os.Chmod(gitDir, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(gitDir, 0o700) })
			},
			wantErr: "create exclude dir",
		},
		{
			name: "exclude file is read-only",
			root: true,
			arrange: func(t *testing.T, _, exclude string) {
				t.Helper()
				if err := os.Chmod(exclude, 0o400); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: "write ",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if testCase.root && os.Geteuid() == 0 {
				t.Skip("permission bits do not bind root")
			}
			dir, exclude := initRepo(t)
			testCase.arrange(t, dir, exclude)
			_, err := Add(dir, Plan{Targets: []string{"cursor"}})
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, testCase.wantErr)
			}
			if count := strings.Count(err.Error(), exclude); count > 1 {
				t.Fatalf("error repeats the path %d times: %v", count, err)
			}
		})
	}
}

func touchAll(t *testing.T, dir string, entries []string) {
	t.Helper()

	for _, entry := range entries {
		name, isDir := strings.CutSuffix(entry, "/")
		path := filepath.Join(dir, name)
		if isDir {
			if err := os.MkdirAll(path, 0o750); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

type addStep struct {
	sub     string
	targets []string
}

type removeCase struct {
	name     string
	existing string
	adds     []addStep
	disk     []string
	removeAt string
	want     []string
	absent   []string
}

func (testCase removeCase) arrange(t *testing.T, dir, exclude string) {
	t.Helper()

	if testCase.existing != "" {
		if err := os.WriteFile(exclude, []byte(testCase.existing), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range testCase.adds {
		base := filepath.Join(dir, step.sub)
		if err := os.MkdirAll(base, 0o750); err != nil {
			t.Fatal(err)
		}
		if _, err := Add(base, Plan{Targets: step.targets}); err != nil {
			t.Fatalf("add: %v", err)
		}
	}
	touchAll(t, dir, testCase.disk)
}

func (testCase removeCase) check(t *testing.T, got string) {
	t.Helper()

	for _, want := range testCase.want {
		if !strings.Contains(got, want) {
			t.Errorf("exclude lacks %q:\n%s", want, got)
		}
	}
	for _, absent := range testCase.absent {
		if strings.Contains(got, absent) {
			t.Errorf("exclude still has %q:\n%s", absent, got)
		}
	}
}

func TestRemoveKeepsEntriesStillOnDisk(t *testing.T) {
	t.Parallel()

	testCases := []removeCase{
		{
			name:   "uninstalling cursor keeps the other targets",
			adds:   []addStep{{targets: []string{"claude", "cursor", "codex"}}},
			disk:   []string{".claude/", "AGENTS.md", ".mcp.json", ".codex/", ".agents/"},
			want:   []string{"/.claude/", "/AGENTS.md", "/.mcp.json", "/.codex/", "/.agents/"},
			absent: []string{"/.cursor/"},
		},
		{
			name:     "uninstalling everything drops the block and keeps user lines",
			existing: "mine/\n",
			adds:     []addStep{{targets: []string{"claude", "cursor"}}},
			want:     []string{"mine/"},
			absent:   []string{"pulsarules_cli", "/.claude/"},
		},
		{
			name: "sub directory uninstall leaves the root entries",
			adds: []addStep{
				{targets: []string{"claude"}},
				{sub: "sub", targets: []string{"cursor"}},
			},
			disk:     []string{".claude/", "AGENTS.md", ".mcp.json"},
			removeAt: "sub",
			want:     []string{"/.claude/", "/AGENTS.md"},
			absent:   []string{"/sub/.cursor/"},
		},
		{
			name:     "a stat error other than not-exist keeps the entry",
			existing: "# pulsarules_cli\n/sub/.cursor/\n# end pulsarules_cli\n",
			disk:     []string{"sub"},
			want:     []string{"/sub/.cursor/", "# pulsarules_cli"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir, exclude := initRepo(t)
			testCase.arrange(t, dir, exclude)
			if _, err := Remove(filepath.Join(dir, testCase.removeAt)); err != nil {
				t.Fatalf("remove: %v", err)
			}
			testCase.check(t, readExclude(t, exclude))
		})
	}
}
