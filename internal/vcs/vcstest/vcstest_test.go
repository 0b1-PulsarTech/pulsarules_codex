package vcstest

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestScrubDropsRepositoryVariables(t *testing.T) {
	t.Parallel()
	names := []string{
		"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
		"GIT_COMMON_DIR", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS", "GIT_NAMESPACE",
	}
	environ := make([]string, 0, len(names)+2)
	environ = append(environ, "PATH=/opt/acme/bin", "GIT_EXEC_PATH=/opt/acme/git")
	for _, name := range names {
		environ = append(environ, name+"=/work/acme/decoy")
	}

	env := scrub(environ)

	for _, name := range names {
		if slices.Contains(env, name+"=/work/acme/decoy") {
			t.Errorf("scrub kept %s", name)
		}
	}
	for _, want := range []string{
		"PATH=/opt/acme/bin", "GIT_EXEC_PATH=/opt/acme/git", "GIT_AUTHOR_EMAIL=" + authorEmail,
	} {
		if !slices.Contains(env, want) {
			t.Errorf("scrub lost %s: %v", want, env)
		}
	}
}

func TestScrubPinsGlobalAndSystemConfig(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/work/acme/gitconfig")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "0")

	Scrub()

	if got := os.Getenv("GIT_CONFIG_GLOBAL"); got != os.DevNull {
		t.Errorf("GIT_CONFIG_GLOBAL = %q, want %q", got, os.DevNull)
	}
	if got := os.Getenv("GIT_CONFIG_NOSYSTEM"); got != "1" {
		t.Errorf("GIT_CONFIG_NOSYSTEM = %q, want 1", got)
	}
}

func TestGitIgnoresInheritedRepository(t *testing.T) {
	decoy := filepath.Join(t.TempDir(), "decoy.git")
	Git(t, filepath.Dir(decoy), "init", "-q", "--bare", decoy)
	before := Git(t, decoy, "count-objects")
	configBefore := readConfig(t, filepath.Join(decoy, "config"))
	t.Setenv("GIT_DIR", decoy)
	t.Setenv("GIT_WORK_TREE", t.TempDir())
	t.Setenv("GIT_INDEX_FILE", filepath.Join(decoy, "index"))

	work := t.TempDir()
	Init(t, work)
	GitWithEnv(t, work, []string{"GIT_AUTHOR_DATE=2024-01-01T00:00:00Z"},
		"commit", "-q", "--allow-empty", "-m", "one")

	if got := Git(t, work, "rev-parse", "--git-dir"); got != ".git" {
		t.Errorf("git dir = %q, want .git", got)
	}
	want := authorName + " <" + authorEmail + ">"
	if got := Git(t, work, "log", "-1", "--format=%an <%ae>"); got != want {
		t.Errorf("identity = %q, want %q", got, want)
	}
	if got := Git(t, decoy, "count-objects"); got != before {
		t.Errorf("decoy objects = %q, want %q", got, before)
	}
	if got := readConfig(t, filepath.Join(decoy, "config")); got != configBefore {
		t.Errorf("decoy config changed:\n%s", got)
	}
}

func TestGitInputFeedsStdin(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	Init(t, work)

	got := GitInput(t, work, "hello\n", "hash-object", "--stdin")

	if want := "ce013625030ba8dba906f756967f9e9ca394464a"; got != want {
		t.Errorf("hash = %q, want %q", got, want)
	}
}

func readConfig(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	return string(content)
}

func TestTryReportsFailureWithoutFailingTheTest(t *testing.T) {
	t.Parallel()
	work := t.TempDir()
	Init(t, work)

	out, err := Try(t, work, "rev-parse", "--verify", "refs/heads/absent")

	if err == nil {
		t.Fatalf("Try succeeded with output %q, want an error", out)
	}
}

func TestScrubUnsetsRepositoryVariables(t *testing.T) {
	t.Setenv("GIT_DIR", "/work/acme/decoy")
	t.Setenv("GIT_INDEX_FILE", "/work/acme/decoy/index")
	t.Setenv("GIT_EXEC_PATH", "/opt/acme/git")

	Scrub()

	for _, name := range []string{"GIT_DIR", "GIT_INDEX_FILE"} {
		if value, set := os.LookupEnv(name); set {
			t.Errorf("%s = %q after Scrub, want unset", name, value)
		}
	}
	if got := os.Getenv("GIT_EXEC_PATH"); got != "/opt/acme/git" {
		t.Errorf("GIT_EXEC_PATH = %q, want it kept", got)
	}
}
