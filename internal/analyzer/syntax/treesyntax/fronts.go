package treesyntax

import (
	"path/filepath"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/rust"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/docs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/rustfacts"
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

func frontFor(path string) front {
	// The provider only receives the languages it declares, so what is not Rust is Python.
	if language.ForExtension(filepath.Ext(path)).ID == language.Rust {
		return rustFront()
	}
	return pythonFront()
}

func rustFront() front {
	return front{
		id:      language.Rust,
		name:    "tree-sitter:rust",
		grammar: rust.Language,
		collect: collectRust,
		isEntry: rustfacts.IsEntry,
	}
}

func collectRust(root *ts.Node, source syntax.Source) syntax.File {
	facts := rustfacts.Collect(root, rust.Language(), source.Content)
	facts.Caps = rustfacts.Caps
	return facts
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
