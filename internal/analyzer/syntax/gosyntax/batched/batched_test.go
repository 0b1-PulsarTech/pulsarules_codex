package batched

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func batchSources(sizes map[string]int) []syntax.Source {
	sources := make([]syntax.Source, 0, len(sizes))
	for path, size := range sizes {
		sources = append(sources, syntax.Source{Path: path, Content: make([]byte, size)})
	}
	slices.SortFunc(sources, func(left, right syntax.Source) int {
		return strings.Compare(left.Path, right.Path)
	})
	return sources
}

func TestBatches(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		sizes  map[string]int
		budget uint64
		want   string
	}{
		{name: "no sources make no batch", budget: 10},
		{
			name:   "directories fill a batch up to the budget",
			sizes:  map[string]int{"a/x.go": 4, "b/x.go": 6, "c/x.go": 1},
			budget: 10,
			want:   "a/x.go b/x.go|c/x.go",
		},
		{
			name:   "a file over the budget goes alone",
			sizes:  map[string]int{"a/x.go": 1, "b/big.go": 50, "c/x.go": 1},
			budget: 10,
			want:   "a/x.go|b/big.go|c/x.go",
		},
		{
			name:   "a directory over the budget stays whole",
			sizes:  map[string]int{"a/x.go": 8, "a/y.go": 8, "b/x.go": 1},
			budget: 10,
			want:   "a/x.go a/y.go|b/x.go",
		},
		{
			name:   "files of one directory meet across the input order",
			sizes:  map[string]int{"a/x.go": 1, "a/b/x.go": 1, "a/z.go": 1},
			budget: 1,
			want:   "a/x.go a/z.go|a/b/x.go",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var rows []string
			for _, batch := range batches(batchSources(testCase.sizes), testCase.budget) {
				var paths []string
				for _, source := range batch {
					paths = append(paths, source.Path)
				}
				rows = append(rows, strings.Join(paths, " "))
			}
			if got := strings.Join(rows, "|"); got != testCase.want {
				t.Fatalf("batches() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func batchedCorpus(neighbours func(string) []string) syntax.Corpus {
	files := map[string]string{
		"a/a.go":      "package a\n\nimport \"app/errs\"\n\nvar ErrMissing = errs.Build(\"x\")\n",
		"a/more.go":   "package a\n\nfunc use() error { return ErrMissing }\n",
		"errs/e.go":   "package errs\n\nfunc Build(msg string) error { return nil }\n",
		"broken/b.go": "package\n",
	}
	corpus := syntax.Corpus{
		Read: func(path string) ([]byte, bool) {
			src, ok := files[path]
			return []byte(src), ok
		},
		Module:     func() string { return "app" },
		Neighbours: neighbours,
	}
	for path, content := range files {
		corpus.Sources = append(
			corpus.Sources, syntax.Source{Path: path, Content: []byte(content)},
		)
	}
	slices.SortFunc(corpus.Sources, func(left, right syntax.Source) int {
		return strings.Compare(left.Path, right.Path)
	})
	return corpus
}

func encoded(t *testing.T, provider syntax.Provider, corpus syntax.Corpus) string {
	t.Helper()

	summaries, err := provider.Summarize(context.Background(), corpus)
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	body, err := json.Marshal(summaries)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(body)
}

func TestProvider_Summarize(t *testing.T) {
	t.Parallel()

	cache := astcache.New()
	whole := batchedCorpus(nil)
	for _, source := range whole.Sources {
		_, _ = cache.Parse(source.Path, source.Content)
	}
	want := encoded(t, gosyntax.New(cache), whole)
	listed := func(dir string) []string {
		if dir == "errs" {
			return []string{"errs/e.go"}
		}
		return nil
	}

	testCases := []struct {
		name       string
		budget     uint64
		neighbours func(string) []string
	}{
		{name: "one directory a batch", budget: 0},
		{name: "one directory a batch with neighbours", budget: 0, neighbours: listed},
		{name: "everything in one batch", budget: 1 << 30},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := encoded(t, New(testCase.budget), batchedCorpus(testCase.neighbours))
			if got != want {
				t.Fatalf("Summarize() = %s\nwant %s", got, want)
			}
		})
	}
}

func TestProvider_Summarize_Cancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := New(0).Summarize(ctx, batchedCorpus(nil))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want %v", err, context.Canceled)
	}
}

func TestProvider_Languages(t *testing.T) {
	t.Parallel()

	got, want := New(0).Languages(), gosyntax.New(nil).Languages()
	if !slices.Equal(got, want) {
		t.Fatalf("Languages() = %v, want %v", got, want)
	}
}
