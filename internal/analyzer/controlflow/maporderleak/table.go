package maporderleak

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func unordered() map[language.ID][]syntax.Container {
	insertion := []syntax.Container{}
	return map[language.ID][]syntax.Container{
		language.Go:         {syntax.ContainerMap},
		language.Python:     {syntax.ContainerSet},
		language.Dart:       {syntax.ContainerHashMap, syntax.ContainerHashSet},
		language.TypeScript: insertion,
		language.JavaScript: insertion,
		language.Svelte:     insertion,
	}
}
