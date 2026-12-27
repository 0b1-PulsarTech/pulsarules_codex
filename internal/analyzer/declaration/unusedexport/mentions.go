package unusedexport

import (
	"bytes"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordscan"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type mentions map[string]int

func countMentions(sources source.Provider, wanted map[string]bool) mentions {
	const maxMentionBytes = 1 << 20
	counts := mentions{}
	sources.Walk(func(file, ext string) bool {
		content, ok := sources.Read(file)
		if !ok || len(content) > maxMentionBytes || !canMention(file, ext, content) {
			return true
		}
		comments := slices.DeleteFunc(syntax.ScanComments(ext, content), isAnnotation)
		text := wordscan.Blank(string(content), comments)
		for _, word := range wordscan.Words(text) {
			if wanted[word] {
				counts[word]++
			}
		}
		for _, name := range importedNames(text) {
			if key := importPrefix + name; wanted[key] {
				counts[key]++
			}
		}
		return true
	})
	return counts
}

func isAnnotation(comment syntax.Comment) bool {
	// swag reads types from lines such as "// @Success 200 {object} models.Reply".
	text := strings.TrimLeft(comment.Text, "/#-* \t")
	return comment.Line == comment.EndLine && len(text) > 1 && text[0] == '@' &&
		unicode.IsLetter(rune(text[1]))
}

func canMention(file, ext string, content []byte) bool {
	// A launch script such as bin/server has no extension that names its language.
	return isMentionExtension(ext) || isMakefile(file) || bytes.HasPrefix(content, []byte("#!"))
}

func isMakefile(file string) bool {
	name := path.Base(file)
	return name == "Makefile" || name == "makefile" || name == "GNUmakefile"
}

func isMentionExtension(ext string) bool {
	switch ext {
	case ".html", ".json", ".jsonc", ".toml", ".yaml", ".yml", ".templ", ".tmpl", ".gohtml", ".mk",
		".css", ".scss":
		return true
	}
	return language.ForExtension(ext).ID != ""
}
