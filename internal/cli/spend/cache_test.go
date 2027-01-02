package spend

import (
	"bytes"
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
)

func TestCommand_Cache(t *testing.T) {
	t.Parallel()

	home, project := t.TempDir(), t.TempDir()
	seed(t, home, project)
	var out bytes.Buffer
	if err := bound(t, "--project", project, "--cache").
		Run(&out, Collaborators{Home: home}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if want := "s1 calls=1 losses=0 fresh/call=7 read/call=0\n"; out.String() != want {
		t.Errorf("report = %q, want %q", out.String(), want)
	}
}

func TestCommand_CacheUsage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		args []string
	}{
		{"a grouping", []string{"--cache", "--by", "tool"}},
		{"a host without the cache report", []string{"--host", "codex"}},
		{"an agent with no record of its calls", []string{"--cache", "--host", "antigravity"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := bound(t, testCase.args...).Run(&bytes.Buffer{}, Collaborators{Home: t.TempDir()})
			if !errors.Is(err, command.ErrUsage) {
				t.Errorf("Run() = %v, want a usage error", err)
			}
		})
	}
}
