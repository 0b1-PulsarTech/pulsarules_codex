package registry

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type HistoryReader interface {
	RangeMessages(rng string) ([]vcs.Message, error)
	AddedBlobs(rng string) ([]vcs.AddedBlob, error)
	StreamBlobs(
		oids []string, maxBytes int, visit func(oid string, content []byte),
	) (vcs.Skipped, error)
	RangeNote(rng string) string
	RootSubjects() ([]string, error)
	IsShallow() (bool, error)
	AuthorEmail() (string, error)
	CommitterEmail() (string, error)
}
