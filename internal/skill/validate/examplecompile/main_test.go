package examplecompile

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}
