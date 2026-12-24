package batched

import (
	"context"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

var _ syntax.Provider = (*Provider)(nil)

type Provider struct {
	budget uint64
}

func New(budget uint64) *Provider {
	return &Provider{budget: budget}
}

func (provider *Provider) Languages() []language.ID { return []language.ID{language.Go} }

func (provider *Provider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	summaries := make(map[string]*syntax.File, len(corpus.Sources))
	corpus.Neighbours = withSources(corpus)
	for _, batch := range batches(corpus.Sources, provider.budget) {
		// The trees of one batch become garbage before the next one is parsed.
		cache := astcache.New()
		for _, source := range batch {
			// The cache keeps the failure, and the summary of that file reports it.
			_, _ = cache.Parse(source.Path, source.Content)
		}
		narrowed := corpus
		narrowed.Sources = batch
		part, err := gosyntax.New(cache).Summarize(ctx, narrowed)
		maps.Copy(summaries, part)
		if err != nil {
			return summaries, err
		}
	}
	return summaries, nil
}

func batches(sources []syntax.Source, budget uint64) [][]syntax.Source {
	ordered := slices.Clone(sources)
	slices.SortStableFunc(ordered, func(left, right syntax.Source) int {
		return strings.Compare(path.Dir(left.Path), path.Dir(right.Path))
	})
	// A directory never splits, because its files are read against each other; one bigger than
	// the budget is a batch of its own.
	var found [][]syntax.Source
	start, held := 0, uint64(0)
	for next := 0; next < len(ordered); {
		dir, end, size := path.Dir(ordered[next].Path), next, uint64(0)
		for ; end < len(ordered) && path.Dir(ordered[end].Path) == dir; end++ {
			size += uint64(len(ordered[end].Content))
		}
		if next > start && held+size > budget {
			found, start, held = append(found, ordered[start:next]), next, 0
		}
		held, next = held+size, end
	}
	if start < len(ordered) {
		found = append(found, ordered[start:])
	}
	return found
}

func withSources(corpus syntax.Corpus) func(dir string) []string {
	byDir := make(map[string][]string)
	for _, source := range corpus.Sources {
		dir := path.Dir(source.Path)
		byDir[dir] = append(byDir[dir], source.Path)
	}
	// An imported directory may sit in another batch, so its corpus sources are listed beside
	// its neighbours and read again from there.
	neighbours := corpus.Neighbours
	return func(dir string) []string {
		var listed []string
		if neighbours != nil {
			listed = neighbours(dir)
		}
		files := slices.Concat(listed, byDir[dir])
		slices.Sort(files)
		return slices.Compact(files)
	}
}
