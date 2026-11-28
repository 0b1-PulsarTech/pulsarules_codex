package uninstall

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func seedGitProject(tb testing.TB) (projectDir string) {
	tb.Helper()

	stub := tb.TempDir()
	if err := os.WriteFile(
		filepath.Join(stub, "gopls"), []byte("#!/bin/sh\nexit 0\n"), 0o700,
	); err != nil {
		tb.Fatal(err)
	}
	tb.Setenv("PATH", stub+string(os.PathListSeparator)+os.Getenv("PATH"))
	projectDir = tb.TempDir()
	initCmd := exec.CommandContext(tb.Context(), "git", "-C", projectDir, "init", "-q")
	if out, err := initCmd.CombinedOutput(); err != nil {
		tb.Fatalf("git init: %v\n%s", err, out)
	}
	if err := os.WriteFile(
		filepath.Join(projectDir, ".gitignore"),
		[]byte("keep\n"),
		0o600,
	); err != nil {
		tb.Fatal(err)
	}
	return projectDir
}

func readIgnoreFiles(tb testing.TB, projectDir string) (rootIgnore, exclude string) {
	tb.Helper()

	rootRaw, rootErr := os.ReadFile(filepath.Join(projectDir, ".gitignore"))
	excludeRaw, excludeErr := os.ReadFile(filepath.Join(projectDir, ".git", "info", "exclude"))
	if rootErr != nil || excludeErr != nil {
		tb.Fatalf("read ignore files: %v, %v", rootErr, excludeErr)
	}
	return string(rootRaw), string(excludeRaw)
}

//nolint:paralleltest // the gopls stub needs t.Setenv, which bars t.Parallel.
func TestRun_CleansExcludeAndGitignoreWhateverModeInstalled(t *testing.T) {
	testCases := []struct {
		name string
		mode string
	}{
		{"installed in exclude mode", "exclude"},
		{"installed in gitignore mode", "gitignore"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			projectDir := seedGitProject(t)
			wired := testWiring(t)
			args := []string{
				"--project", projectDir, "--skills", "go-style", "--languages", "go",
				"--no-git-hooks", "--ignore-in", testCase.mode,
			}
			if err := runInstall(t, wired, args); err != nil {
				t.Fatalf("install: %v", err)
			}
			if err := (&Command{project: projectDir}).Run(wired.index, wired.targets); err != nil {
				t.Fatalf("uninstall: %v", err)
			}
			rootIgnore, exclude := readIgnoreFiles(t, projectDir)
			if rootIgnore != "keep\n" || strings.Contains(exclude, "pulsarules_cli") {
				t.Errorf("root .gitignore = %q, exclude = %q, want both clean", rootIgnore, exclude)
			}
		})
	}
}

//nolint:paralleltest // the gopls stub needs t.Setenv, which bars t.Parallel.
func TestRun_UnwritableExcludeIsOnlyAWarning(t *testing.T) {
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
			tb.Cleanup(func() { _ = os.Chmod(exclude, 0o600) })
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.root && os.Geteuid() == 0 {
				t.Skip("permission bits do not bind root")
			}
			projectDir := seedGitProject(t)
			wired := testWiring(t)
			args := []string{
				"--project",
				projectDir,
				"--skills",
				"go-style",
				"--languages",
				"go",
				"--no-git-hooks",
			}
			if err := runInstall(t, wired, args); err != nil {
				t.Fatalf("install: %v", err)
			}
			testCase.arrange(t, filepath.Join(projectDir, ".git", "info", "exclude"))
			if err := (&Command{project: projectDir}).Run(wired.index, wired.targets); err != nil {
				t.Fatalf("uninstall: %v", err)
			}
		})
	}
}
