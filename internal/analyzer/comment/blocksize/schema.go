package blocksize

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	maxLines   int
	extensions []string
}

func schema() pass.Schema[settings] {
	const defaultMaxCommentLines = 3
	// Three lines fit one wrapped sentence; a fourth starts a paragraph.
	return pass.NewSchema(
		pass.Int(
			paramMaxLines, "lines a comment block may hold", defaultMaxCommentLines,
			func(cfg *settings, value int) { cfg.maxLines = value },
		).LoosensWhenRaised(),
		pass.Extensions(
			language.SourceExtensions(), "every source extension",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	)
}
