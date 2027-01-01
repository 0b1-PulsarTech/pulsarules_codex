package syntax

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func NewBoundedCache(providers []Provider, corpus Corpus, limit time.Duration) *Cache {
	cache := &Cache{files: map[string]*File{}}
	cache.build = func() {
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		cache.run(ctx, providers, corpus)
		// Providers stop on the context, so what is left is partial and is dropped whole.
		if ctx.Err() != nil {
			cache.files = map[string]*File{}
			cache.unavailable = nil
			cache.partial = true
		}
	}
	return cache
}

func Join(parts ...*Cache) *Cache {
	cache := &Cache{files: map[string]*File{}}
	cache.build = func() {
		for _, part := range parts {
			if part == nil {
				continue
			}
			part.ensure()
			maps.Copy(cache.files, part.files)
			cache.unavailable = append(cache.unavailable, part.unavailable...)
			cache.partial = cache.partial || part.partial
		}
	}
	return cache
}

func (cache *Cache) Partial() bool {
	if cache == nil {
		return false
	}
	cache.ensure()
	return cache.partial
}

func (cache *Cache) Failures() []Unavailable {
	// A cache nothing asked for decided no verdict, so reading it here would only cost time.
	if cache == nil || !cache.isBuilt.Load() {
		return nil
	}
	return append(cache.Unavailable(), cache.unreadFiles()...)
}

func (cache *Cache) unreadFiles() []Unavailable {
	type cause struct {
		language language.ID
		reason   string
	}
	var found []Unavailable
	index := map[cause]int{}
	for _, path := range slices.Sorted(maps.Keys(cache.files)) {
		file := cache.files[path]
		if !file.IsUnread {
			continue
		}
		key := cause{language: file.Language, reason: file.ParseError}
		pos, isSeen := index[key]
		if !isSeen {
			pos, index[key] = len(found), len(found)
			found = append(found, Unavailable{
				Language: file.Language, Reason: path + ": " + file.ParseError,
			})
		}
		found[pos].Files++
	}
	return found
}
