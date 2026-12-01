package searchintent

import (
	"path"
	"slices"
	"strings"
)

func ignoredExts() []string {
	return []string{".log", ".txt", ".json", ".md", ".yaml", ".yml", ".out"}
}

func ignoredTypes() []string {
	return []string{"log", "txt", "text", "json", "md", "markdown", "yaml", "yml", "out"}
}

func extOf(token string) string { return strings.ToLower(path.Ext(token)) }

func (one search) includedGlobs() []string {
	var kept []string
	for _, glob := range one.globs {
		if !strings.HasPrefix(glob, "!") {
			kept = append(kept, glob)
		}
	}
	return kept
}

func (one search) ignored() bool {
	for _, kind := range one.types {
		if slices.Contains(ignoredTypes(), strings.ToLower(kind)) {
			return true
		}
	}
	for _, token := range slices.Concat(one.includedGlobs(), one.paths) {
		if slices.Contains(ignoredExts(), extOf(token)) {
			return true
		}
	}
	return false
}

func (one search) weakSymbol() (weak, ok bool) {
	if one.find {
		return false, true
	}
	switch symbolStrength(one.pattern) {
	case plainWord:
		return true, true
	case symbol:
		return false, true
	default:
		return false, false
	}
}

func (one search) names(lang Language) bool {
	for _, kind := range one.types {
		if slices.Contains(lang.Types, strings.ToLower(kind)) {
			return true
		}
	}
	for _, token := range slices.Concat(one.includedGlobs(), one.paths) {
		if slices.Contains(lang.Exts, extOf(token)) {
			return true
		}
	}
	return false
}
