package install

import (
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitInit(tb testing.TB, dir string, args ...string) {
	tb.Helper()

	full := append([]string{"-C", dir}, args...)
	if out, err := exec.CommandContext(tb.Context(), "git", full...).CombinedOutput(); err != nil {
		tb.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func seedTree(tb testing.TB, root string, files map[string]string) {
	tb.Helper()

	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
}

func readOrEmpty(tb testing.TB, path string) (content string, present bool) {
	tb.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(raw), true
}

func runInstall(tb testing.TB, project string, extra ...string) error {
	tb.Helper()

	_, _, err := runInstallOutput(tb, project, extra...)
	return err
}

func runInstallOutput(
	tb testing.TB,
	project string,
	extra ...string,
) (stdout, stderr string, err error) {
	tb.Helper()

	cmd := &Command{}
	flagSet := flag.NewFlagSet("install", flag.ContinueOnError)
	flagSet.SetOutput(io.Discard)
	cmd.Bind(flagSet)
	args := append([]string{
		"--project", project, "--skills", "go-style", "--languages", "go", "--no-git-hooks",
	}, extra...)
	if err = flagSet.Parse(args); err != nil {
		return "", "", err
	}
	stdout, stderr = captureStreams(tb, func() { err = testWiring(tb).run(cmd) })
	return stdout, stderr, err
}

//nolint:paralleltest // stubGoplsSoClaudeMCPIsWired needs t.Setenv, which bars t.Parallel.
func TestInstall_IgnoreIn(t *testing.T) {
	const ownedMCPLines = "# Installed by pulsarules_cli\n.mcp.json\n"

	testCases := []struct {
		name            string
		inRepo          bool
		flag            []string
		seed            map[string]string
		wantRoot        string
		wantRootPresent bool
		wantNested      bool
		wantExclude     bool
	}{
		{"auto in git", true, nil, nil, "", false, false, true},
		{"auto outside git", false, nil, nil, ownedMCPLines, true, true, false},
		{
			"gitignore flag in git", true,
			[]string{"--ignore-in", "gitignore"},
			nil,
			ownedMCPLines, true, true, true,
		},
		{
			"migration keeps user lines", true, nil,
			map[string]string{
				".gitignore":         "node_modules\n" + ownedMCPLines,
				".claude/.gitignore": "# Installed by pulsarules_cli\n/bin/\n/hooks/\n",
			},
			"node_modules\n", true, false, true,
		},
		{
			"migration leaves a hand-written ignore", true, nil,
			map[string]string{".gitignore": ".mcp.json\n"},
			".mcp.json\n", true, false, true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			stubGoplsSoClaudeMCPIsWired(t)
			dir := t.TempDir()
			if testCase.inRepo {
				gitInit(t, dir, "init", "-q")
			}
			seedTree(t, dir, testCase.seed)
			if err := runInstall(t, dir, testCase.flag...); err != nil {
				t.Fatalf("install: %v", err)
			}
			root, present := readOrEmpty(t, filepath.Join(dir, ".gitignore"))
			if root != testCase.wantRoot || present != testCase.wantRootPresent {
				t.Errorf(
					"root .gitignore = %q (present %v), want %q",
					root,
					present,
					testCase.wantRoot,
				)
			}
			_, nested := readOrEmpty(t, filepath.Join(dir, ".claude", ".gitignore"))
			if nested != testCase.wantNested {
				t.Errorf(".claude/.gitignore present = %v, want %v", nested, testCase.wantNested)
			}
			exclude, _ := readOrEmpty(t, filepath.Join(dir, ".git", "info", "exclude"))
			if has := strings.Contains(exclude, "/.mcp.json"); has != testCase.wantExclude {
				t.Errorf(
					"exclude has /.mcp.json = %v, want %v:\n%s",
					has,
					testCase.wantExclude,
					exclude,
				)
			}
		})
	}
}

//nolint:paralleltest // stubGoplsSoClaudeMCPIsWired needs t.Setenv, which bars t.Parallel.
func TestInstall_IgnoreIn_Placement(t *testing.T) {
	testCases := []struct {
		name  string
		setup func(tb testing.TB, repo string) (project, exclude string)
		want  string
	}{
		{
			"subdirectory", func(tb testing.TB, repo string) (string, string) {
				tb.Helper()
				sub := filepath.Join(repo, "svc")
				seedTree(tb, sub, map[string]string{"keep": ""})
				return sub, filepath.Join(repo, ".git", "info", "exclude")
			}, "/svc/.mcp.json",
		},
		{
			"linked worktree", func(tb testing.TB, repo string) (string, string) {
				tb.Helper()
				gitInit(tb, repo, "-c", "user.name=acme", "-c", "user.email=a@example.test",
					"commit", "-q", "--allow-empty", "-m", "seed")
				linked := filepath.Join(filepath.Dir(repo), "linked")
				gitInit(tb, repo, "worktree", "add", "-q", linked)
				return linked, filepath.Join(repo, ".git", "info", "exclude")
			}, "/.mcp.json",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			stubGoplsSoClaudeMCPIsWired(t)
			repo := filepath.Join(t.TempDir(), "repo")
			if err := os.Mkdir(repo, 0o750); err != nil {
				t.Fatal(err)
			}
			gitInit(t, repo, "init", "-q")
			project, excludePath := testCase.setup(t, repo)
			if err := runInstall(t, project); err != nil {
				t.Fatalf("install: %v", err)
			}
			exclude, _ := readOrEmpty(t, excludePath)
			if !strings.Contains(exclude, testCase.want) {
				t.Errorf("exclude = %q, want %q", exclude, testCase.want)
			}
			if _, present := readOrEmpty(t, filepath.Join(project, ".gitignore")); present {
				t.Error("a .gitignore was written in the project")
			}
		})
	}
}

func TestInstall_IgnoreIn_RejectsUnknownValue(t *testing.T) {
	t.Parallel()

	err := runInstall(t, t.TempDir(), "--ignore-in", "tracked")
	if err == nil || !strings.Contains(err.Error(), "unknown ignore mode") {
		t.Fatalf("err = %v, want unknown ignore mode", err)
	}
}

//nolint:paralleltest // stubGoplsSoClaudeMCPIsWired needs t.Setenv, which bars t.Parallel.
func TestInstall_ExcludeFailureFallsBackToGitignore(t *testing.T) {
	testCases := []struct {
		name    string
		root    bool
		arrange func(tb testing.TB, exclude string)
	}{
		{"exclude is a directory", false, func(tb testing.TB, exclude string) {
			tb.Helper()
			if err := os.Remove(exclude); err != nil {
				tb.Fatal(err)
			}
			if err := os.MkdirAll(exclude, 0o750); err != nil {
				tb.Fatal(err)
			}
		}},
		{"exclude is unreadable", true, func(tb testing.TB, exclude string) {
			tb.Helper()
			if err := os.Chmod(exclude, 0); err != nil {
				tb.Fatal(err)
			}
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			stubGoplsSoClaudeMCPIsWired(t)
			if testCase.root && os.Geteuid() == 0 {
				t.Skip("permission bits do not bind root")
			}
			dir := t.TempDir()
			gitInit(t, dir, "init", "-q")
			testCase.arrange(t, filepath.Join(dir, ".git", "info", "exclude"))
			stdout, stderr, err := runInstallOutput(t, dir)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			if !strings.Contains(stderr+stdout, "falling back to gitignore") {
				t.Errorf("no fallback note:\n%s\n%s", stdout, stderr)
			}
			assertGitignoreFiles(t, dir)
		})
	}
}

//nolint:paralleltest // stubGoplsSoClaudeMCPIsWired needs t.Setenv, which bars t.Parallel.
func TestInstall_ExplicitExcludeOutsideGitSaysItFellBack(t *testing.T) {
	stubGoplsSoClaudeMCPIsWired(t)
	dir := t.TempDir()
	stdout, stderr, err := runInstallOutput(t, dir, "--ignore-in", "exclude")
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if !strings.Contains(stderr+stdout, "--ignore-in exclude fell back to gitignore") {
		t.Errorf("no fallback note:\n%s\n%s", stdout, stderr)
	}
}

func TestInstall_IgnoreIn_RejectsEmptyValue(t *testing.T) {
	t.Parallel()

	err := runInstall(t, t.TempDir(), "--ignore-in", "")
	if err == nil || !strings.Contains(err.Error(), "unknown ignore mode") {
		t.Fatalf("err = %v, want unknown ignore mode", err)
	}
}

func assertGitignoreFiles(tb testing.TB, dir string) {
	tb.Helper()

	if _, present := readOrEmpty(tb, filepath.Join(dir, ".claude", ".gitignore")); !present {
		tb.Error("generated files were left unignored: no .claude/.gitignore")
	}
	root, _ := readOrEmpty(tb, filepath.Join(dir, ".gitignore"))
	if !strings.Contains(root, ".mcp.json") {
		tb.Errorf("root .gitignore = %q, want .mcp.json", root)
	}
}
