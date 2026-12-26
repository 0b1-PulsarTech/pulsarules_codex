package unusedexport

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordscan"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type mentions map[string]int

func countMentions(sources source.Provider, wanted map[string]bool) mentions {
	const maxMentionBytes = 1 << 20
	counts := mentions{}
	sources.Walk(func(path, ext string) bool {
		if !isMentionExtension(ext) {
			return true
		}
		content, ok := sources.Read(path)
		if !ok || len(content) > maxMentionBytes {
			return true
		}
		text := wordscan.Blank(string(content), syntax.ScanComments(ext, content))
		for _, word := range wordscan.Words(text) {
			if wanted[word] {
				counts[word]++
			}
		}
		return true
	})
	return counts
}

func isMentionExtension(ext string) bool {
	switch ext {
	case ".html", ".json", ".jsonc", ".toml", ".yaml", ".yml", ".templ", ".tmpl",
		".css", ".scss":
		return true
	}
	return language.ForExtension(ext).ID != ""
}
