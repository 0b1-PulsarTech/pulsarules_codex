package syntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestNewCache_Comments(t *testing.T) {
	t.Parallel()

	contents := map[string]string{
		"a.go":     "package a\n// kept\n",
		"b.sql":    "-- note\nselect 1;\n",
		"c.py":     "# py\n",
		"d.xyz":    "// nothing\n",
		"gone.go":  "// unread\n",
		"README.q": "// x\n",
	}
	read := func(path string) ([]byte, bool) {
		content, ok := contents[path]
		return []byte(content), ok && path != "gone.go"
	}
	testCases := []struct {
		name         string
		path         string
		omit         []string
		wantFront    string
		wantLanguage language.ID
		wantLines    []int
		wantFound    bool
	}{
		{
			name: "provider file gets comments and keeps its front",
			path: "a.go", wantFound: true, wantLanguage: language.Go, wantLines: []int{2},
		},
		{
			name: "file no provider claims becomes a lexer unit",
			path: "b.sql", wantFound: true, wantFront: "lexer",
			wantLanguage: language.SQL, wantLines: []int{1},
		},
		{
			name: "omitted provider file falls back to a lexer unit",
			path: "a.go", omit: []string{"a.go"}, wantFound: true, wantFront: "lexer",
			wantLanguage: language.Go, wantLines: []int{2},
		},
		{name: "unknown extension gets no unit", path: "d.xyz"},
		{name: "unreadable source gets no unit", path: "gone.go"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			provider := &fakeProvider{
				language: language.Go, languages: goLanguages(), omit: testCase.omit,
			}
			cache := NewCache(
				[]Provider{provider},
				Corpus{Root: "root", Sources: toSources(testCase.path), Read: read},
			)

			file, found := cache.Get(testCase.path)
			if found != testCase.wantFound {
				t.Fatalf("Get(%q) found = %v, want %v", testCase.path, found, testCase.wantFound)
			}
			if !found {
				return
			}
			var gotLines []int
			for _, comment := range file.Comments {
				gotLines = append(gotLines, comment.Line)
			}
			if !file.Caps.Has(CapComments) || file.Front != testCase.wantFront ||
				file.Language != testCase.wantLanguage || !slices.Equal(gotLines, testCase.wantLines) {
				t.Fatalf("file = %+v, want front %q language %q lines %v",
					file, testCase.wantFront, testCase.wantLanguage, testCase.wantLines)
			}
		})
	}
}

func TestNewCache_LexerUnitKeepsProviderFacts(t *testing.T) {
	t.Parallel()

	own := []Comment{{Line: 9, EndLine: 9, Text: "// own"}}
	provider := &fakeProvider{language: language.Go, languages: goLanguages(), comments: own}
	cache := NewCache(
		[]Provider{provider},
		Corpus{
			Root: "root", Sources: toSources("a.go"),
			Read: func(string) ([]byte, bool) { return []byte("// other\n"), true },
		},
	)

	file, _ := cache.Get("a.go")
	if !slices.Equal(file.Comments, own) || !file.Caps.Has(CapComments) {
		t.Fatalf("Comments = %+v caps %v, want the provider's own", file.Comments, file.Caps)
	}
}

func assertNotSummarised(t *testing.T, cache *Cache, path string) {
	t.Helper()

	if file, ok := cache.Get(path); ok && file.Front != "lexer" {
		t.Fatalf("Get(%q) = %+v, want no provider summary", path, file)
	}
}
