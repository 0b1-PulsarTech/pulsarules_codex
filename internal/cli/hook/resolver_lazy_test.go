package hook

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestCommand_ResolverLoadsNothingUntilUsed(t *testing.T) {
	t.Parallel()

	loads := 0
	load := func(string) (*projectfile.File, error) {
		loads++
		return &projectfile.File{}, nil
	}
	env := flags.Environment{Home: t.TempDir(), ProjectDir: t.TempDir()}

	got := New(env).resolver(load)

	if got == nil {
		t.Fatal("resolver = nil, want one for a project dir")
	}
	if loads != 0 {
		t.Errorf("config loads at construction = %d, want 0", loads)
	}
	first, second := got(), got()
	if first != second {
		t.Error("resolver built twice, want one shared resolver")
	}
	if loads != 1 {
		t.Errorf("config loads after use = %d, want 1", loads)
	}
}
