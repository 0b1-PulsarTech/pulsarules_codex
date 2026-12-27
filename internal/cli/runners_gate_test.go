package cli

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
)

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestGateCollaborators_ScratchRoot(t *testing.T) {
	cache := t.TempDir()
	testCases := []struct{ name, cache, want string }{
		{"the chosen cache home", cache, cache},
		{"a relative cache home is no scratch root", "cache", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", testCase.cache)
			got := gateCollaborators(bootstrap.Services{}, flags.Environment{}).ScratchRoot
			if got != testCase.want {
				t.Fatalf("ScratchRoot = %q, want %q", got, testCase.want)
			}
		})
	}
}
