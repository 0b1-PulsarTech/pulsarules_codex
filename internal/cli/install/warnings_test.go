package install

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
)

//nolint:paralleltest // captureStreams and the gopls stub bar t.Parallel.
func TestRun_SharedWarningPrintsOncePerInstall(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	stubGoplsSoClaudeMCPIsWired(t)
	home, projectDir := t.TempDir(), t.TempDir()
	cmd := New(flags.Environment{Home: home, CodexHome: filepath.Join(home, "codex")})
	cmd.project = projectDir
	cmd.target = []string{"claude", "codex"}
	cmd.skills = []string{"go-style"}
	cmd.languages = []string{"go"}

	var err error
	_, stderr := captureStreams(t, func() { err = testWiring(t).run(cmd) })
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	const mismatch = "gopls unknown on PATH"
	if got := strings.Count(stderr, mismatch); got != 1 {
		t.Errorf("%q printed %d times, want once:\n%s", mismatch, got, stderr)
	}
}
