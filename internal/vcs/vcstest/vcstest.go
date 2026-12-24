package vcstest

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const (
	authorName  = "Test Author"
	authorEmail = "author@example.test"
)

func Env() []string {
	return scrub(os.Environ())
}

func scrub(environ []string) []string {
	const identityCount = 8
	env := make([]string, 0, len(environ)+identityCount)
	for _, entry := range environ {
		if !isRepositoryVariable(entry) {
			env = append(env, entry)
		}
	}
	return append(env,
		"GIT_AUTHOR_NAME="+authorName,
		"GIT_AUTHOR_EMAIL="+authorEmail,
		"GIT_COMMITTER_NAME="+authorName,
		"GIT_COMMITTER_EMAIL="+authorEmail,
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func Scrub() {
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if isRepositoryVariable(entry) {
			_ = os.Unsetenv(name)
		}
	}
	_ = os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

func isRepositoryVariable(entry string) bool {
	return strings.HasPrefix(entry, "GIT_") && !strings.HasPrefix(entry, "GIT_EXEC_PATH=")
}

func Git(tb testing.TB, dir string, args ...string) string {
	tb.Helper()
	return run(tb, dir, "", nil, args)
}

func GitWithEnv(tb testing.TB, dir string, extra []string, args ...string) string {
	tb.Helper()
	return run(tb, dir, "", extra, args)
}

func GitInput(tb testing.TB, dir, input string, args ...string) string {
	tb.Helper()
	return run(tb, dir, input, nil, args)
}

func Init(tb testing.TB, dir string) {
	tb.Helper()
	Git(tb, dir, "init", "-q", "-b", "main")
}

func Try(tb testing.TB, dir string, args ...string) (string, error) {
	tb.Helper()
	return invoke(tb, dir, "", nil, args)
}

func TryWithEnv(tb testing.TB, dir string, extra []string, args ...string) (string, error) {
	tb.Helper()
	return invoke(tb, dir, "", extra, args)
}

func run(tb testing.TB, dir, input string, extra, args []string) string {
	tb.Helper()
	out, err := invoke(tb, dir, input, extra, args)
	if err != nil {
		tb.Fatalf("git %v: %v", args, err)
	}
	return out
}

func invoke(tb testing.TB, dir, input string, extra, args []string) (string, error) {
	tb.Helper()
	//nolint:gosec // The arguments come from the calling test, never from input.
	cmd := exec.CommandContext(tb.Context(), "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(Env(), extra...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return stdout.String(), fmt.Errorf("%w\n%s%s", err, stdout.String(), stderr.String())
	}
	return strings.TrimRight(stdout.String(), "\n"), nil
}
