package syntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestCache_Files(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		paths []string
		want  []string
	}{
		{
			"sorted by path",
			[]string{"b/b.go", "a/z.go", "a/a.go"},
			[]string{"a/a.go", "a/z.go", "b/b.go"},
		},
		{"empty corpus", nil, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeProvider{language: language.Go, languages: []language.ID{language.Go}}
			sources := make([]Source, 0, len(testCase.paths))
			for _, path := range testCase.paths {
				sources = append(sources, Source{Path: path})
			}
			cache := NewCache([]Provider{fake}, Corpus{
				Sources: sources,
				Read:    func(string) ([]byte, bool) { return []byte("x"), true },
			})
			var got []string
			for file := range cache.Files() {
				got = append(got, file.Path)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Files() paths = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCache_Files_NilCache(t *testing.T) {
	t.Parallel()

	var cache *Cache
	for range cache.Files() {
		t.Fatal("a nil cache yielded a file")
	}
}
