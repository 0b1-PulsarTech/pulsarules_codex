package formatdrift

import (
	"os/exec"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func biomeExtensions() []string {
	return language.Extensions(language.TypeScript, language.JavaScript, language.Svelte)
}

func findBiomeConfig(files source.Provider, file string) (rel, name string, content []byte) {
	// Biome's own discovery: the nearest biome.json or biome.jsonc decides the style.
	return nearestConfig(files, file, []string{"biome.json", "biome.jsonc"}, nil)
}

func autoCommands() [][]string {
	var commands [][]string
	if _, err := exec.LookPath("biome"); err == nil {
		argv, _ := formatterArgv("biome", 0)
		commands = append(commands, argv)
	}
	return commands
}

func isUnstyledBiome(work job, extension string) bool {
	// Biome has no canonical default style (tabs, 80 columns), so no config declares none.
	return isBiomeFile(extension) && work.mod == nil
}

func isBiomeFile(extension string) bool {
	return slices.Contains(biomeExtensions(), extension)
}
