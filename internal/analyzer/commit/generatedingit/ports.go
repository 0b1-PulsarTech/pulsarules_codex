package generatedingit

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type gitReader interface {
	IsMerging() (bool, error)
	RangeCommits(rng string) ([]vcs.Commit, error)
	BlobHeads(refs []vcs.BlobRef) (map[vcs.BlobRef][]byte, error)
}
