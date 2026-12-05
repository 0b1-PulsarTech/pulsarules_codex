package formatdrift

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func ruffConfigNames() []string {
	return []string{".ruff.toml", "ruff.toml", "pyproject.toml"}
}

func findRuffConfig(files source.Provider, file string) (rel, name string, content []byte) {
	// Ruff's own discovery: the nearest config file with a ruff table decides the style.
	return nearestConfig(files, file, ruffConfigNames(), hasRuffTable)
}

func hasRuffTable(name string, text []byte) bool {
	return name != "pyproject.toml" || strings.Contains(string(text), "[tool.ruff")
}
