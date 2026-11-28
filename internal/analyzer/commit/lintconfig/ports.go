package lintconfig

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type stagedReader interface {
	StagedNumstat() ([]vcs.NumstatEntry, error)
	IsMerging() (bool, error)
	Blob(side vcs.Side, path string) (string, error)
}
