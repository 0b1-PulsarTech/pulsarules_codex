package syntax

import (
	"context"
	"errors"
	"iter"
	"maps"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	notSummarised = "not summarised"
	FrontLexer    = "lexer"
)

type Unavailable struct {
	Language language.ID
	Files    int
	Reason   string
	// Tool names the binary the provider could not find; empty when the cause is another one.
	Tool string
}

type Cache struct {
	once        sync.Once
	isBuilt     atomic.Bool
	build       func()
	files       map[string]*File
	unavailable []Unavailable
	partial     bool
}

type Corpus struct {
	Root    string
	Sources []Source
	Read    func(string) ([]byte, bool)
	Module  func() string
	// Neighbours lists the source files of one directory, changed or not.
	Neighbours func(dir string) []string
}

func NewCache(providers []Provider, corpus Corpus) *Cache {
	cache := &Cache{files: map[string]*File{}}
	// No caller holds a context, so the lazy build starts from Background.
	cache.build = func() { cache.run(context.Background(), providers, corpus) }
	return cache
}

func (cache *Cache) run(ctx context.Context, providers []Provider, corpus Corpus) {
	grouped := make([][]Source, len(providers))
	var lexed []Source
	for _, source := range corpus.Sources {
		id := language.ForExtension(language.Extension(source.Path)).ID
		if id == "" {
			continue
		}
		content, ok := corpus.Read(source.Path)
		if !ok {
			continue
		}
		source.Content = content
		lexed = append(lexed, source)
		idx := slices.IndexFunc(providers, func(provider Provider) bool {
			return slices.Contains(provider.Languages(), id)
		})
		if idx >= 0 {
			grouped[idx] = append(grouped[idx], source)
		}
	}
	for idx, provider := range providers {
		if len(grouped[idx]) > 0 {
			narrowed := corpus
			narrowed.Sources = grouped[idx]
			cache.summarize(ctx, provider, narrowed)
		}
	}
	cache.addComments(lexed)
}

func (cache *Cache) addComments(sources []Source) {
	for _, source := range sources {
		ext := language.Extension(source.Path)
		file := cache.files[source.Path]
		if file == nil {
			file = &File{
				Path:     source.Path,
				Language: language.ForExtension(ext).ID,
				Front:    FrontLexer,
			}
			cache.files[source.Path] = file
		}
		if !file.Caps.Has(CapComments) {
			file.Comments = ScanComments(ext, source.Content)
			file.Caps |= CapComments
		}
	}
}

func (cache *Cache) summarize(ctx context.Context, provider Provider, corpus Corpus) {
	summaries, err := provider.Summarize(ctx, corpus)
	reason, tool := notSummarised, ""
	if err != nil {
		reason = err.Error()
		if execErr, found := errors.AsType[*exec.Error](err); found &&
			errors.Is(execErr, exec.ErrNotFound) {
			tool = execErr.Name
		}
	}
	var missing []string
	for _, source := range corpus.Sources {
		provided := summaries[source.Path]
		if provided == nil {
			missing = append(missing, source.Path)
			continue
		}
		// The provider owns its result; a shared one would race when two caches stamp it.
		file := *provided
		if file.Language == "" {
			file.Language = language.ForExtension(language.Extension(source.Path)).ID
		}
		file.Path = source.Path
		cache.files[source.Path] = &file
	}
	cache.recordMissing(missing, Unavailable{Reason: reason, Tool: tool})
}

func (cache *Cache) recordMissing(missing []string, cause Unavailable) {
	counts := map[language.ID]int{}
	for _, path := range missing {
		counts[language.ForExtension(language.Extension(path)).ID]++
	}
	for _, id := range slices.Sorted(maps.Keys(counts)) {
		cause.Language, cause.Files = id, counts[id]
		cache.unavailable = append(cache.unavailable, cause)
	}
}

func (cache *Cache) ensure() {
	cache.once.Do(func() {
		cache.build()
		cache.isBuilt.Store(true)
	})
}

func (cache *Cache) Get(path string) (*File, bool) {
	if cache == nil {
		return nil, false
	}
	cache.ensure()
	file, ok := cache.files[path]
	return file, ok
}

func (cache *Cache) Files() iter.Seq[*File] {
	return func(yield func(*File) bool) {
		if cache == nil {
			return
		}
		cache.ensure()
		for _, path := range slices.Sorted(maps.Keys(cache.files)) {
			if !yield(cache.files[path]) {
				return
			}
		}
	}
}

func (cache *Cache) Unavailable() []Unavailable {
	if cache == nil {
		return nil
	}
	cache.ensure()
	return slices.Clone(cache.unavailable)
}
