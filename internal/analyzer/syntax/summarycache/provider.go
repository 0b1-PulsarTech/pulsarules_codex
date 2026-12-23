package summarycache

import (
	"context"
	"encoding/json"
	"slices"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

var _ syntax.Provider = (*provider)(nil)

type KeyedProvider interface {
	syntax.Provider
	SummaryInputs(corpus syntax.Corpus) func(path string) string
}

type provider struct {
	inner KeyedProvider
	store *Store
}

func Wrap(providers []syntax.Provider, store *Store) []syntax.Provider {
	if store == nil {
		return providers
	}
	wrapped := slices.Clone(providers)
	for idx, inner := range wrapped {
		// Go and SQL parse in process and name no inputs, so they stay out of the cache.
		if keyed, ok := inner.(KeyedProvider); ok {
			wrapped[idx] = &provider{inner: keyed, store: store}
		}
	}
	return wrapped
}

func (cached *provider) Languages() []language.ID { return cached.inner.Languages() }

func (cached *provider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	keys := cached.keys(corpus)
	files := make(map[string]*syntax.File, len(corpus.Sources))
	var unseen []syntax.Source
	for _, source := range corpus.Sources {
		if file := cached.load(keys[source.Path]); file != nil {
			files[source.Path] = file
			continue
		}
		unseen = append(unseen, source)
	}
	if len(unseen) == 0 {
		return files, nil
	}
	corpus.Sources = unseen
	parsed, err := cached.inner.Summarize(ctx, corpus)
	for path, file := range parsed {
		files[path] = file
		cached.save(keys[path], file)
	}
	cached.store.Prune()
	// Unwrapped: a finding prints it, and it must read the same with the cache off.
	return files, err
}

func (cached *provider) keys(corpus syntax.Corpus) map[string]string {
	found := make(map[string]string, len(corpus.Sources))
	inputs := cached.inner.SummaryInputs(corpus)
	for _, source := range corpus.Sources {
		// JSON replaces invalid UTF-8, so such a summary would not come back as it was.
		if !utf8.Valid(source.Content) {
			continue
		}
		key, ok := cached.store.Key(Subject{Source: source, Inputs: inputs(source.Path)})
		if !ok {
			break
		}
		found[source.Path] = key
	}
	return found
}

func (cached *provider) load(key string) *syntax.File {
	if key == "" {
		return nil
	}
	body, ok := cached.store.Load(key)
	if !ok {
		return nil
	}
	var file *syntax.File
	if json.Unmarshal(body, &file) != nil {
		return nil
	}
	return file
}

func (cached *provider) save(key string, file *syntax.File) {
	// A parse error may be a timeout or a memory kill, so that file is parsed again next run.
	if key == "" || file == nil || file.ParseError != "" {
		return
	}
	body, err := json.Marshal(file)
	if err != nil {
		return
	}
	cached.store.Save(key, body)
}
