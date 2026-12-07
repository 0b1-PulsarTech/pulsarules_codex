package treesyntax

import (
	"fmt"
	"path/filepath"

	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sandbox"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const frontName = "tree-sitter:python"

func newSummary(path string) *syntax.File {
	return &syntax.File{
		Path: path, Language: language.Python, Front: frontName,
		Entry: filepath.Base(path) == "__main__.py",
	}
}

func handleRequest(request sandbox.Request) (result *syntax.File) {
	summary := newSummary(request.Source.Path)
	defer func() {
		if recovered := recover(); recovered != nil {
			summary.ParseError = fmt.Sprintf("skipped: parser failed: %v", recovered)
			result = summary
		}
	}()
	tree, err := parse(request.Source.Content)
	if err != nil {
		summary.ParseError = fmt.Sprintf("skipped: parser limit reached: %v", err)
		return summary
	}
	defer tree.Release()
	facts := pyfacts.Collect(
		tree.RootNode(), python.Language(), request.Source.Content, request.Source.Path,
	)
	facts.Path, facts.Front, facts.Caps = summary.Path, frontName, pyfacts.Caps
	facts.Entry = summary.Entry
	if request.Source.IsTest {
		facts.DocSites = docs.ExemptFunctions(facts.DocSites)
		// A test module runs top to bottom as a script, so its bindings are body locals.
		facts.Declarations = nil
	}
	return &facts
}
