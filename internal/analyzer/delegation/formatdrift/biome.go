package formatdrift

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func biomeLanguages() []language.ID {
	return []language.ID{language.TypeScript, language.JavaScript, language.Svelte}
}

func biomeExtensions() []string {
	return language.Extensions(biomeLanguages()...)
}

func findBiomeConfig(files source.Provider, file string) (rel, name string, content []byte) {
	// Biome's own discovery: the nearest biome.json or biome.jsonc decides the style.
	return nearestConfig(files, file, []string{"biome.json", "biome.jsonc"}, nil)
}
