package jsrules

import (
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/budget"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type Tool string

const (
	ESLint Tool = "eslint"
	Biome  Tool = "biome"
	Svelte Tool = "svelte"
)

type Lookup func(rule string) (config string)

func ToolFor(directive string) (tool Tool, isJS bool) {
	for _, candidate := range []Tool{ESLint, Biome, Svelte} {
		if strings.HasPrefix(directive, string(candidate)+"-") {
			return candidate, true
		}
	}
	return "", false
}

func Read(files source.Provider, tool Tool, filePath string) Lookup {
	if files == nil {
		return unproven
	}
	switch tool {
	case Biome:
		return readBiome(files, filePath)
	case ESLint:
		return readESLint(files, filePath)
	case Svelte:
		return readSvelte(files, filePath)
	}
	return unproven
}

func unproven(string) string { return "" }

func ancestors(filePath string) []string {
	var dirs []string
	for dir := path.Dir(filePath); ; dir = path.Dir(dir) {
		dirs = append(dirs, dir)
		if dir == "." || dir == "/" {
			return dirs
		}
	}
}

type config struct {
	path string
	raw  []byte
}

func nearest(files source.Provider, filePath string, names []string) (found config, isFound bool) {
	for _, dir := range ancestors(filePath) {
		if found, isFound = readFirst(files, dir, names); isFound {
			return found, true
		}
	}
	return config{}, false
}

func readFirst(files source.Provider, dir string, names []string) (found config, isFound bool) {
	// The first name found in a directory is the only one the tool reads there.
	for _, name := range names {
		candidate := path.Join(dir, name)
		raw, isRead := files.Read(candidate)
		if !isRead {
			continue
		}
		if len(raw) > budget.MaxFileBytes {
			raw = nil
		}
		return config{path: candidate, raw: raw}, true
	}
	return config{}, false
}
