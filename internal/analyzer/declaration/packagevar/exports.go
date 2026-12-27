package packagevar

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/kitlayout"
)

func isMutableState(decl syntax.Declaration) bool {
	if decl.Kind == "final" {
		return decl.Init == "call" || decl.Init == "composite"
	}
	return decl.Kind == "var"
}

func isFrameworkExport(file string, unit *syntax.File, decl syntax.Declaration) bool {
	if decl.Private {
		return false
	}
	base := path.Base(filepath.ToSlash(file))
	switch {
	case kitlayout.IsRouteModule(file):
		// A SvelteKit route module exports values the framework reads by name, as go:embed pins a var.
		return true
	case kitlayout.IsHooksModule(file):
		return true
	case unit.Language == language.Svelte && decl.Ctor == "Symbol":
		// A context key crosses components only as an export of the module script.
		return true
	}
	// Svelte shares reactive state across components only as a rune exported from a .svelte module.
	isRuneModule := strings.HasSuffix(base, ".svelte.ts") || strings.HasSuffix(base, ".svelte.js")
	return isRuneModule && len(unit.Declarations) == 1
}
