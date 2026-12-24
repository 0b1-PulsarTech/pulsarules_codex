package jsrules

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func readSvelte(files source.Provider, filePath string) Lookup {
	found, isFound := svelteConfig(files, filePath)
	if !isFound || slices.Contains([]string{".ts", ".mts", ".cts"}, path.Ext(found.path)) {
		return unproven
	}
	module, isReadable := parseModule(found.raw)
	if !isReadable {
		return unproven
	}
	compilerOptions := module.member(module.exported, "compilerOptions")
	// svelte-check and the editor ignore onwarn, so only the filter turns a warning off for them.
	drops := module.filterDrops(module.member(compilerOptions, "warningFilter"))
	return func(rule string) string {
		// Svelte 5 still takes the hyphenated spelling in a directive.
		code := strings.ReplaceAll(rule, "-", "_")
		if drops(code) {
			return found.path
		}
		return ""
	}
}
