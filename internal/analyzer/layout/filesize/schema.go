package filesize

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	maxLines   int
	errorLines int
	extensions []string
}

func schema() pass.Schema[settings] {
	const defaultMaxLines = 180
	return pass.NewSchema(
		pass.Int(
			ParamMaxLines, "lines a source file may hold; a test gets 2.6 times", defaultMaxLines,
			func(cfg *settings, value int) { cfg.maxLines = value },
		).PerPath().LoosensWhenRaised(),
		pass.Count(
			ParamErrorLines, "hard cap reported as an error; 0 is off", 0,
			func(cfg *settings, value int) { cfg.errorLines = value },
		).PerPath().LoosensWhenRaised().ZeroDisables(),
		pass.Extensions(
			language.SourceExtensions(), "every source extension",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
	).Across(func(cfg settings) string {
		if cfg.errorLines > 0 && cfg.errorLines <= cfg.maxLines {
			return ParamErrorLines + ": must be above " + ParamMaxLines
		}
		return ""
	})
}
