package valuedecls

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type unit struct {
	path string
	fset *token.FileSet
	tree *ast.File
}

type Index struct {
	corpus syntax.Corpus
	parsed func(string) *ast.File
	fset   *token.FileSet
	dirs   map[string]*dirUses
}

func NewIndex(corpus syntax.Corpus, parsed func(string) *ast.File, fset *token.FileSet) *Index {
	return &Index{corpus: corpus, parsed: parsed, fset: fset, dirs: map[string]*dirUses{}}
}

func (index *Index) usesOf(dir string) *dirUses {
	if uses, ok := index.dirs[dir]; ok {
		return uses
	}
	units, complete := index.dirUnits(dir)
	uses := scanDir(units, complete)
	index.dirs[dir] = uses
	return uses
}

func (index *Index) dirUnits(dir string) ([]unit, bool) {
	var units []unit
	seen := make(map[string]bool)
	for _, source := range index.corpus.Sources {
		if path.Dir(source.Path) != dir {
			continue
		}
		seen[source.Path] = true
		if tree := index.parsed(source.Path); tree != nil {
			units = append(units, unit{path: source.Path, fset: index.fset, tree: tree})
		}
	}
	if index.corpus.Neighbours == nil || index.corpus.Read == nil {
		return units, true
	}
	// A missed file hides references, so a used declaration would read as single-use.
	complete := true
	for _, file := range index.corpus.Neighbours(dir) {
		if seen[file] {
			continue
		}
		fset := token.NewFileSet()
		content, ok := index.corpus.Read(file)
		tree, err := parser.ParseFile(fset, file, content, parser.SkipObjectResolution)
		if !ok || err != nil {
			complete = false
			continue
		}
		units = append(units, unit{path: file, fset: fset, tree: tree})
	}
	return units, complete
}
