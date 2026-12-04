package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestReleaseGoWork_KeepsItWhileAConfigNamesIt(t *testing.T) {
	isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")
	path, err := GoWork(repoDir, []string{"a", "b"})
	if err != nil || path == "" {
		t.Fatalf("GoWork = %q, %v", path, err)
	}
	naming := filepath.Join(t.TempDir(), "config.toml")
	if err = os.WriteFile(naming, []byte("env = { GOWORK = \""+path+"\" }\n"), 0o600); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	plain := filepath.Join(t.TempDir(), "plain.toml")
	if err = os.WriteFile(plain, []byte("model = \"acme\"\n"), 0o600); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	missing := filepath.Join(t.TempDir(), "absent.toml")
	testCases := []struct {
		name     string
		configs  []string
		wantKept bool
	}{
		{name: "a config names it", configs: []string{plain, naming}, wantKept: true},
		{name: "no config names it", configs: []string{plain, missing}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if err = os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err = os.WriteFile(path, []byte("go 1.22\n"), 0o600); err != nil {
				t.Fatalf("rewrite go.work: %v", err)
			}
			if err = ReleaseGoWork(repoDir, testCase.configs...); err != nil {
				t.Fatalf("ReleaseGoWork: %v", err)
			}
			_, statErr := os.Stat(path)
			if kept := statErr == nil; kept != testCase.wantKept {
				t.Errorf("go.work kept = %v (%v), want %v", kept, statErr, testCase.wantKept)
			}
		})
	}
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestResolve_BlockedCachePathWarnsAndLeavesGOWORKOut(t *testing.T) {
	cache := isolatedCache(t)
	for _, name := range []string{"pulsarules", "pulsarules_cli"} {
		if err := os.WriteFile(
			filepath.Join(cache, name),
			[]byte("owner file"),
			0o600,
		); err != nil {
			t.Fatalf("block %s: %v", name, err)
		}
	}
	fakeOnPath(t, "gopls")
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")

	plan := Resolve(Request{
		Repo: repoDir, Languages: []language.ID{language.Go}, GoModules: []string{"a", "b"},
	})
	if len(plan.Servers) != 1 || plan.Servers[0].Env["GOWORK"] != "" {
		t.Errorf("servers = %+v, want gopls without GOWORK", plan.Servers)
	}
	if len(plan.Warnings) != 1 {
		t.Errorf("warnings = %q, want exactly one", plan.Warnings)
	}
}
