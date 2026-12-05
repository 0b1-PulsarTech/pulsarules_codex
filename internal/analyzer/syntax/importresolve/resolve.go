package importresolve

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Index struct {
	known  map[string]bool
	order  []string
	finder *pathalias.Finder
}

func New(paths []string, read func(string) ([]byte, bool)) Index {
	index := Index{
		known:  make(map[string]bool, len(paths)),
		order:  slices.Sorted(slices.Values(paths)),
		finder: pathalias.NewFinder(read),
	}
	for _, name := range paths {
		index.known[name] = true
	}
	return index
}

func (index Index) Resolve(
	importer string, lang language.ID, literal string,
) (string, bool) {
	literal = strings.Trim(literal, "'\"`")
	if lang == language.Python {
		return index.resolvePython(importer, literal)
	}
	switch {
	case strings.HasPrefix(literal, "."):
		return index.resolveTS(path.Join(path.Dir(importer), literal))
	case strings.HasPrefix(literal, "$lib/"):
		return index.resolveSuffix("src/lib/"+strings.TrimPrefix(literal, "$lib/"), tsCandidates)
	}
	return index.resolveAlias(importer, literal)
}

func (index Index) resolveSuffix(
	base string, candidates func(string) []string,
) (string, bool) {
	wanted := candidates(base)
	found := ""
	for _, name := range index.order {
		matches := slices.ContainsFunc(wanted, func(candidate string) bool {
			return name == candidate || strings.HasSuffix(name, "/"+candidate)
		})
		if !matches {
			continue
		}
		// Two files fit the same module path: the specifier is ambiguous, so no edge is drawn.
		if found != "" {
			return "", false
		}
		found = name
	}
	return found, found != ""
}
