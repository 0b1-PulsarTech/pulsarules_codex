package treesyntax

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	if RunChild(os.Args, os.Exit) {
		return
	}
	os.Exit(m.Run())
}

func withContent(texts map[string]string) syntax.Corpus {
	sources := make([]syntax.Source, 0, len(texts))
	for path, text := range texts {
		sources = append(sources, syntax.Source{Path: path, Content: []byte(text)})
	}
	read := func(path string) ([]byte, bool) {
		text, ok := texts[path]
		return []byte(text), ok
	}
	return syntax.Corpus{Sources: sources, Read: read}
}
