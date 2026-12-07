package workaround

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	extensions []string
	phrases    []string
}

func defaultPhrases() []string {
	return []string{
		"for now", "temporary", "workaround", "hack", "quick fix", "do not remove",
		"don't touch", "IMPORTANT:", "too risky", "fine for now", "until we",
	}
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Extensions(
			language.SourceExtensions(), "every source extension",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
		pass.Strings(
			"phrases", "words and phrases that mark a workaround comment; an all-caps entry "+
				"matches that case only", defaultPhrases(),
			func(cfg *settings, value []string) { cfg.phrases = value },
		),
	)
}
