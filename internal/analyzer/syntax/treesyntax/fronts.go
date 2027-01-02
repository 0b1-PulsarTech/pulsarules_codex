package treesyntax

import (
	"path/filepath"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const pythonFrontName = "tree-sitter:python"

type front struct {
	id      language.ID
	name    string
	grammar func() *ts.Language
	collect func(root *ts.Node, source syntax.Source) syntax.File
	isEntry func(path string) bool
}

func pythonFront() front {
	return front{
		id:      language.Python,
		name:    pythonFrontName,
		grammar: python.Language,
		collect: collectPython,
		isEntry: func(path string) bool { return filepath.Base(path) == "__main__.py" },
	}
}

func collectPython(root *ts.Node, source syntax.Source) syntax.File {
	facts := pyfacts.Collect(root, python.Language(), source.Content, source.Path)
	facts.Caps = pyfacts.Caps
	if source.IsTest {
		facts.DocSites = docs.ExemptFunctions(facts.DocSites)
		// A test module runs top to bottom as a script, so its bindings are body locals.
		facts.Declarations = nil
	}
	return facts
}
