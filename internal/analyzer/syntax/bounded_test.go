package syntax

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type stallProvider struct {
	stalls   bool
	stopped  atomic.Bool
	finished atomic.Bool
}

func (provider *stallProvider) Languages() []language.ID { return []language.ID{language.Dart} }

func (provider *stallProvider) Summarize(
	ctx context.Context, corpus Corpus,
) (map[string]*File, error) {
	defer provider.finished.Store(true)
	if provider.stalls {
		<-ctx.Done()
		provider.stopped.Store(true)
		return map[string]*File{"lib/a.dart": {Path: "lib/a.dart"}}, ctx.Err()
	}
	files := map[string]*File{}
	for _, source := range corpus.Sources {
		files[source.Path] = &File{Path: source.Path, Language: language.Dart}
	}
	return files, nil
}

func TestBoundedCache_Budget(t *testing.T) {
	t.Parallel()

	const limit = 2 * time.Second
	testCases := []struct {
		name        string
		stalls      bool
		wantFiles   []string
		wantPartial bool
	}{
		{"finishes inside the budget", false, []string{"lib/a.dart"}, false},
		{"expires and drops the half-built result", true, nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				provider := &stallProvider{stalls: testCase.stalls}
				cache := NewBoundedCache(
					[]Provider{provider},
					Corpus{Sources: toSources("lib/a.dart"), Read: allRead},
					limit,
				)
				var got []string
				for file := range cache.Files() {
					got = append(got, file.Path)
				}
				if !slices.Equal(got, testCase.wantFiles) {
					t.Fatalf("files = %v, want %v", got, testCase.wantFiles)
				}
				if cache.Partial() != testCase.wantPartial {
					t.Fatalf("Partial = %v, want %v", cache.Partial(), testCase.wantPartial)
				}
				if testCase.stalls && !provider.stopped.Load() {
					t.Fatal("provider kept working after the budget expired")
				}
				if !provider.finished.Load() {
					t.Fatal("provider still running when the cache returned")
				}
			})
		})
	}
}

func TestJoin_MergesAndKeepsPartial(t *testing.T) {
	t.Parallel()

	whole := NewCache([]Provider{&fakeProvider{language: language.Go, languages: goLanguages()}},
		Corpus{Sources: toSources("a.go"), Read: allRead})
	expired := NewBoundedCache(
		[]Provider{&stallProvider{stalls: true}},
		Corpus{Sources: toSources("lib/a.dart"), Read: allRead},
		-time.Second,
	)
	joined := Join(nil, whole, expired)
	var got []string
	for file := range joined.Files() {
		got = append(got, file.Path)
	}
	if want := []string{"a.go"}; !slices.Equal(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
	if !joined.Partial() {
		t.Fatal("Partial = false, want true")
	}
}

func TestCache_Failures(t *testing.T) {
	t.Parallel()

	failing := func() (*fakeProvider, *Cache) {
		provider := &fakeProvider{languages: []language.ID{language.Dart}, noResults: true}
		return provider, NewCache([]Provider{provider}, Corpus{
			Sources: []Source{{Path: "a.dart"}},
			Read:    func(string) ([]byte, bool) { return nil, true },
		})
	}
	t.Run("a cache nothing read has no failure and stays unread", func(t *testing.T) {
		t.Parallel()

		provider, cache := failing()
		if got := cache.Failures(); got != nil {
			t.Errorf("Failures() = %+v, want none", got)
		}
		if len(provider.calls) != 0 {
			t.Errorf("provider calls = %d, want 0", len(provider.calls))
		}
	})
	t.Run("a cache that was read names what it lost", func(t *testing.T) {
		t.Parallel()

		_, cache := failing()
		cache.Get("a.dart")
		want := []Unavailable{{Language: language.Dart, Files: 1, Reason: "not summarised"}}
		if got := cache.Failures(); !slices.Equal(got, want) {
			t.Errorf("Failures() = %+v, want %+v", got, want)
		}
	})
	t.Run("files the reader gave up on are named by their first", func(t *testing.T) {
		t.Parallel()

		cache := NewCache([]Provider{unreadProvider{}}, Corpus{
			Sources: []Source{{Path: "b.py"}, {Path: "a.py"}, {Path: "broken.py"}},
			Read:    func(string) ([]byte, bool) { return nil, true },
		})
		cache.Get("a.py")
		want := []Unavailable{{
			Language: language.Python, Files: 2,
			Reason: "a.py: skipped: parse exceeded the 10s time limit",
		}}
		if got := cache.Failures(); !slices.Equal(got, want) {
			t.Errorf("Failures() = %+v, want %+v", got, want)
		}
	})
	t.Run("no cache has no failure", func(t *testing.T) {
		t.Parallel()

		var cache *Cache
		if got := cache.Failures(); got != nil {
			t.Errorf("Failures() = %+v, want none", got)
		}
	})
}

type unreadProvider struct{}

func (unreadProvider) Languages() []language.ID { return []language.ID{language.Python} }

func (unreadProvider) Summarize(_ context.Context, corpus Corpus) (map[string]*File, error) {
	files := map[string]*File{}
	for _, source := range corpus.Sources {
		file := &File{Path: source.Path, ParseError: "line 1: invalid syntax"}
		if source.Path != "broken.py" {
			file.ParseError = "skipped: parse exceeded the 10s time limit"
			file.IsUnread = true
		}
		files[source.Path] = file
	}
	return files, nil
}
