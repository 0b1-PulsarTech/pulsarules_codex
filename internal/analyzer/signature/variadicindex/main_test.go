package variadicindex

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	if scriptfixture.RunChild(os.Args, os.Exit) {
		return
	}
	os.Exit(m.Run())
}
