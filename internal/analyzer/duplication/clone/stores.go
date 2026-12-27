package clone

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func withStores(file *syntax.File, names []string) []string {
	if file.Language != language.Svelte {
		return names
	}
	for _, name := range slices.Clone(names) {
		// $count reads the store that count names, so both spellings are one name.
		store, ok := strings.CutPrefix(name, "$")
		if ok && store != "" && !isRune(name) {
			names = append(names, store)
		}
	}
	return names
}

func isRune(name string) bool {
	return slices.Contains([]string{
		"$state", "$derived", "$effect", "$props", "$bindable", "$inspect", "$host",
	}, name)
}
