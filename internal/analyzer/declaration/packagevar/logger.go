package packagevar

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func isModuleLogger(lang language.ID, decl syntax.Declaration) bool {
	// Python has no keyword for a fixed binding; the reader clears Ctor when a name is rebound.
	if lang != language.Python && decl.Kind != "final" {
		return false
	}
	switch decl.Ctor {
	case "getLogger", "get_logger":
		return true
	case "createLogger", "pino":
		return lang != language.Python && lang != language.Dart
	case "Logger":
		return lang == language.Dart
	}
	return false
}
