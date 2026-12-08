package packagevar

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
	slashed := filepath.ToSlash(file)
	base := path.Base(slashed)
	switch {
	case strings.HasPrefix(base, "+"):
		// A SvelteKit route module exports values the framework reads by name, as go:embed pins a var.
		return true
	case isKitHooksFile(slashed):
		return true
	case unit.Language == language.Svelte && decl.Ctor == "Symbol":
		// A context key crosses components only as an export of the module script.
		return true
	}
	// Svelte shares reactive state across components only as a rune exported from a .svelte module.
	isRuneModule := strings.HasSuffix(base, ".svelte.ts") || strings.HasSuffix(base, ".svelte.js")
	return isRuneModule && len(unit.Declarations) == 1
}

func isKitHooksFile(file string) bool {
	hooks := []string{
		"hooks.ts", "hooks.js", "hooks.client.ts", "hooks.client.js",
		"hooks.server.ts", "hooks.server.js",
	}
	return path.Base(path.Dir(file)) == "src" && slices.Contains(hooks, path.Base(file))
}
