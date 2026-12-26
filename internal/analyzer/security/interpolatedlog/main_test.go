package interpolatedlog

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	if tssyntax.RunChild(os.Args, os.Exit) || treesyntax.RunChild(os.Args, os.Exit) {
		return
	}
	os.Exit(m.Run())
}
