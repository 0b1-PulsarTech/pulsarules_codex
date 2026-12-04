package skillrank

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type fileSet struct {
	paths     []string
	languages []string
	hasTest   bool
}

func newFileSet(paths []string) fileSet {
	var files fileSet
	for _, path := range paths {
		lower := strings.ToLower(path)
		files.paths = append(files.paths, lower)
		if id := language.ForExtension(filepath.Ext(lower)).ID; id != "" {
			files.languages = append(files.languages, string(id))
		}
		files.hasTest = files.hasTest || strings.Contains(filepath.Base(lower), "_test.")
	}
	return files
}

func (files fileSet) evidence(ent entry) Evidence {
	const (
		extensionScore = 2.0
		languageScore  = 1.0
		testFileScore  = 1.5
	)
	var best Evidence
	for _, ext := range ent.extensions {
		if slices.ContainsFunc(
			files.paths,
			func(path string) bool { return strings.HasSuffix(path, ext) },
		) {
			best = fileEvidence(ext, extensionScore)
		}
	}
	for _, lang := range ent.languages {
		if best.Score < languageScore && slices.Contains(files.languages, lang) {
			best = fileEvidence(lang, languageScore)
		}
	}
	if files.hasTest && best.Score < testFileScore && ent.mentionsTest() {
		best = fileEvidence("_test", testFileScore)
	}
	return best
}

func (ent entry) mentionsTest() bool {
	return slices.ContainsFunc(ent.phrases, func(item phrase) bool {
		return slices.Contains(item.stems, "test")
	})
}

func fileEvidence(detail string, score float64) Evidence {
	return Evidence{Kind: KindExtension, Source: SourceFile, Detail: detail, Score: score}
}
