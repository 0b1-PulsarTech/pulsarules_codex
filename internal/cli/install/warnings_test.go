package install

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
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

//nolint:paralleltest // captureStreams and the gopls stub bar t.Parallel.
func TestRun_WarnsOfAMissingPosture(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	stubGoplsSoClaudeMCPIsWired(t)
	testCases := []struct {
		name   string
		target []string
		reads  bool
		want   []string
	}{
		{
			name:   "each installed agent that does not read it",
			target: []string{"claude", "codex", "opencode", "antigravity"},
			want:   []string{"claude", "opencode", "codex", "antigravity"},
		},
		{
			name:   "nothing for an agent that already reads it",
			target: []string{"claude"},
			reads:  true,
		},
		{name: "nothing for a target with no global file", target: []string{"cursor"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			home := t.TempDir()
			if testCase.reads {
				seedPosture(t, home)
			}
			cmd := New(flags.Environment{Home: home})
			cmd.project = t.TempDir()
			cmd.target = testCase.target
			cmd.skills = []string{"go-style"}
			cmd.languages = []string{"go"}

			var err error
			_, stderr := captureStreams(t, func() { err = testWiring(t).run(cmd) })
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			var got []string
			for line := range strings.SplitSeq(stderr, "\n") {
				if _, rest, found := strings.Cut(line, "posture missing for "); found {
					agent, _, _ := strings.Cut(rest, ":")
					got = append(got, agent)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("warned = %q, want %q; stderr:\n%s", got, testCase.want, stderr)
			}
		})
	}
}

func seedPosture(t *testing.T, home string) {
	t.Helper()
	text, err := contract.Posture(testWiring(t).shared.Templates)
	if err != nil {
		t.Fatalf("Posture: %v", err)
	}
	dir := filepath.Join(home, ".claude")
	if err = os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err = os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte(text), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
}
