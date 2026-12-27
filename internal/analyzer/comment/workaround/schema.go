package workaround

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	extensions []string
	phrases    []string
	reasons    []string
}

func defaultPhrases() []string {
	return []string{
		"for now", "temporary", "workaround", "hack", "quick fix", "do not remove",
		"don't touch", "IMPORTANT:", "too risky", "fine for now",
	}
}

func defaultReasons() []string {
	return []string{"because", "since", "due to", "otherwise", "so that", "reason:"}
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
		pass.Strings(
			"reasons", "words that open a written reason; three words of prose after one accept "+
				"the comment, and a card id does not count", defaultReasons(),
			func(cfg *settings, value []string) { cfg.reasons = value },
		),
	)
}
