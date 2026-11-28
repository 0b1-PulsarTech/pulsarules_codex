package historyleak

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"

type source interface {
	RangeMessages(rng string) ([]vcs.Message, error)
	RangeNote(rng string) string
	AddedBlobs(rng string) ([]vcs.AddedBlob, error)
	StreamBlobs(
		oids []string, maxBytes int, visit func(oid string, content []byte),
	) (vcs.Skipped, error)
}
