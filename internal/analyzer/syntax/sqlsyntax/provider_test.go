package sqlsyntax

import (
	"context"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestProvider_Languages(t *testing.T) {
	t.Parallel()

	if got := New().Languages(); !slices.Equal(got, []language.ID{language.SQL}) {
		t.Fatalf("Languages() = %v, want [sql]", got)
	}
}

func TestProvider_Summarize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		content string
		want    []syntax.Statement
		wantErr bool
	}{
		{
			name:    "statements of a schema file",
			path:    "db/schema/lead.sql",
			content: "CREATE TABLE lead (id int);\n",
			want:    []syntax.Statement{{Kind: syntax.StmtCreateTable, Table: "lead", Line: 1}},
		},
		{name: "empty file still summarised", path: "db/empty.sql"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := syntax.Source{Path: testCase.path, Content: []byte(testCase.content)}
			summaries, err := New().Summarize(
				context.Background(), syntax.Corpus{Sources: []syntax.Source{source}})
			if err != nil {
				t.Fatalf("Summarize() error = %v", err)
			}
			file := summaries[testCase.path]
			if file == nil {
				t.Fatalf("no summary for %s", testCase.path)
			}
			type key struct {
				Front    string
				Language language.ID
				Caps     syntax.Caps
			}
			gotKey := key{file.Front, file.Language, file.Caps}
			wantKey := key{frontName, language.SQL, syntax.CapStatements}
			if gotKey != wantKey {
				t.Fatalf("summary key = %+v, want %+v", gotKey, wantKey)
			}
			if !slices.Equal(file.Statements, testCase.want) {
				t.Fatalf("statements = %+v, want %+v", file.Statements, testCase.want)
			}
		})
	}
}

func TestProvider_SummarizeCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := syntax.Source{Path: "a.sql", Content: []byte("SELECT 1;")}
	if _, err := New().Summarize(ctx, syntax.Corpus{Sources: []syntax.Source{source}}); err == nil {
		t.Fatal("Summarize() on a cancelled context returned no error")
	}
}

func TestProvider_ThroughCache(t *testing.T) {
	t.Parallel()

	files := map[string]string{"schema/a.sql": "-- a\nCREATE TABLE a (id int);\n"}
	cache := syntax.NewCache([]syntax.Provider{New()}, syntax.Corpus{
		Sources: []syntax.Source{{Path: "schema/a.sql"}},
		Read: func(path string) ([]byte, bool) {
			content, ok := files[path]
			return []byte(content), ok
		},
	})
	file, ok := cache.Get("schema/a.sql")
	if !ok {
		t.Fatal("no summary for schema/a.sql")
	}
	if !file.Caps.Has(syntax.CapStatements | syntax.CapComments) {
		t.Fatalf("caps %v", file.Caps.Names())
	}
	if len(file.Comments) != 1 {
		t.Fatalf("comments %+v", file.Comments)
	}
}
