package packagevar

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func message(lang language.ID, decl syntax.Declaration) string {
	if lang == language.Go {
		return "package-level var " + decl.Name
	}
	return "top-level " + kindWord(lang, decl.Kind) + " " + decl.Name
}

func suggestion(lang language.ID, decl syntax.Declaration) string {
	const (
		goSuggestion = "move it into the function or struct that owns it, or make it a const"
		goBlankHint  = "call it from a constructor or main instead of an init side effect"
		scriptHint   = "make it const, move the state into a constructor-built object, or mark " +
			"process-lifetime state with pulsarules:process-lifetime <reason>"
	)
	switch {
	case lang != language.Go:
		return scriptHint
	case decl.Name != "_":
		return goSuggestion
	case decl.Assertion == "":
		return goBlankHint
	}
	return goBlankHint + "; to assert an interface write `" + decl.Assertion + "`"
}

func kindWord(lang language.ID, kind string) string {
	if kind != "final" {
		return kind
	}
	// Only Dart has a final keyword; elsewhere a binding fixes the name, not the value.
	if lang == language.Python {
		return "constant"
	}
	if lang == language.Dart {
		return kind
	}
	return "const"
}
