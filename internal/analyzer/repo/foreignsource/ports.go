package foreignsource

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type fileLister interface {
	Files(side vcs.Side, dir string) ([]string, error)
}
