package detect

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func onlyUntargeted(files []string) bool {
	targeted := language.Extensions(All()...)
	markers := markerNames()
	isKnown := false
	for _, file := range files {
		if slices.Contains(markers, path.Base(file)) {
			return false
		}
		ext := strings.ToLower(language.Extension(file))
		if slices.Contains(targeted, ext) {
			return false
		}
		if ext == ".md" || ext == ".markdown" || language.ForExtension(ext).ID != "" {
			isKnown = true
		}
	}
	return isKnown
}

func markerNames() []string {
	var names []string
	for _, rule := range markerRules() {
		names = append(names, rule.names...)
	}
	return names
}
