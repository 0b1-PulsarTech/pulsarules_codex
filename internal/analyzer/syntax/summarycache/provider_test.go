package summarycache

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type parserFake struct {
	summary syntax.File
	inputs  string
	err     error
	parsed  []string
}

func (fake *parserFake) Languages() []language.ID { return []language.ID{language.Dart} }

func (fake *parserFake) SummaryInputs(syntax.Corpus) func(path string) string {
	return func(string) string { return fake.inputs }
}

func (fake *parserFake) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, source := range corpus.Sources {
		fake.parsed = append(fake.parsed, source.Path)
		file := fake.summary
		files[source.Path] = &file
	}
	return files, fake.err
}

type unkeyedFake struct{ syntax.Provider }

func dartSources(contents ...string) []syntax.Source {
	names := []string{"a.dart", "b.dart", "c.dart"}
	sources := make([]syntax.Source, len(contents))
	for idx, content := range contents {
		sources[idx] = syntax.Source{Path: names[idx], Content: []byte(content)}
	}
	return sources
}

func TestProvider_Summarize(t *testing.T) {
	t.Parallel()

	errParser := errors.New("parser gone")
	summary := syntax.File{
		Front: "front", Caps: syntax.CapFunctions | syntax.CapStatements, Blocks: []syntax.Block{},
		Functions: []syntax.Function{{Name: "run", Results: []syntax.Result{{Type: "int"}}}},
	}
	broken := summary
	broken.ParseError = "skipped: parser timeout"
	testCases := []struct {
		name          string
		first, next   parserFake
		before, after []syntax.Source
		wantParsed    []string
		wantErr       error
	}{
		{
			name: "nothing changed", first: parserFake{summary: summary},
			next:   parserFake{err: errParser},
			before: dartSources("a", "b"), after: dartSources("a", "b"),
		},
		{
			name: "one file changed", first: parserFake{summary: summary},
			next:   parserFake{summary: summary},
			before: dartSources("a", "b", "c"), after: dartSources("a", "edited", "c"),
			wantParsed: []string{"b.dart"},
		},
		{
			name: "parse inputs changed", first: parserFake{summary: summary},
			next:   parserFake{summary: summary, inputs: "other alias"},
			before: dartSources("a"), after: dartSources("a"),
			wantParsed: []string{"a.dart"},
		},
		{
			name: "a parse error is never remembered", first: parserFake{summary: broken},
			next:   parserFake{summary: summary},
			before: dartSources("a"), after: dartSources("a"),
			wantParsed: []string{"a.dart"},
		},
		{
			name: "invalid UTF-8 is never remembered", first: parserFake{summary: summary},
			next:   parserFake{summary: summary},
			before: dartSources("\xff"), after: dartSources("\xff"),
			wantParsed: []string{"a.dart"},
		},
		{
			name:  "a failed parser keeps what it finished",
			first: parserFake{summary: summary, err: errParser}, next: parserFake{},
			before: dartSources("a"), after: dartSources("a"),
			wantErr: errParser,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := openTemp(t, LimitDefault)
			run := func(fake *parserFake, sources []syntax.Source) (map[string]*syntax.File, error) {
				cached := Wrap([]syntax.Provider{fake}, store)[0]
				return cached.Summarize(context.Background(), syntax.Corpus{Sources: sources})
			}
			if _, err := run(&testCase.first, testCase.before); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("first run err = %v, want %v", err, testCase.wantErr)
			}
			got, err := run(&testCase.next, testCase.after)
			if err != nil {
				t.Fatalf("second run: %v", err)
			}
			if !slices.Equal(testCase.next.parsed, testCase.wantParsed) {
				t.Fatalf("second run parsed %v, want %v", testCase.next.parsed, testCase.wantParsed)
			}
			want := map[string]*syntax.File{}
			for _, source := range testCase.after {
				want[source.Path] = &summary
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("second run = %+v, want %+v", got, want)
			}
		})
	}
}

func TestWrap(t *testing.T) {
	t.Parallel()

	keyed, unkeyed := &parserFake{}, unkeyedFake{}
	testCases := []struct {
		name       string
		store      *Store
		wantCached []bool
	}{
		{"only a keyed provider is cached", openTemp(t, LimitDefault), []bool{true, false}},
		{"no store caches nothing", nil, []bool{false, false}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var isCached []bool
			for _, wrapped := range Wrap([]syntax.Provider{keyed, unkeyed}, testCase.store) {
				_, ok := wrapped.(*provider)
				isCached = append(isCached, ok)
			}
			if !slices.Equal(isCached, testCase.wantCached) {
				t.Fatalf("cached = %v, want %v", isCached, testCase.wantCached)
			}
		})
	}
}

type partialFake struct {
	parserFake
	answers []string
}

func (fake *partialFake) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, source := range corpus.Sources {
		fake.parsed = append(fake.parsed, source.Path)
		if slices.Contains(fake.answers, source.Path) {
			files[source.Path] = &syntax.File{Front: "front"}
		}
	}
	return files, fake.err
}

func TestProvider_Summarize_PartialAnswer(t *testing.T) {
	t.Parallel()

	errParser := errors.New("parser gone")
	fake := &partialFake{err: errParser, answers: []string{"a.dart"}}
	wrapped := Wrap([]syntax.Provider{fake}, openTemp(t, LimitDefault))[0]
	corpus := syntax.Corpus{Sources: dartSources("one", "two")}
	if _, err := wrapped.Summarize(t.Context(), corpus); !errors.Is(err, errParser) {
		t.Fatalf("first run err = %v, want %v", err, errParser)
	}
	fake.parsed, fake.answers, fake.err = nil, []string{"b.dart"}, nil
	files, err := wrapped.Summarize(t.Context(), corpus)
	if err != nil || files["a.dart"] == nil || files["b.dart"] == nil {
		t.Fatalf("second run = %v, %v", files, err)
	}
	if want := []string{"b.dart"}; !slices.Equal(fake.parsed, want) {
		t.Errorf("parsed again = %v, want %v", fake.parsed, want)
	}
}
