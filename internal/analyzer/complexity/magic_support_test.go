package complexity

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gofixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestMagicNumberAnalyzer_SkipsTestSupport(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want int
	}{
		{name: "production file", path: "internal/app/foo.go", want: 1},
		{name: "test support tree", path: "tests/seed/foo.go", want: 0},
		{name: "dbtest package", path: "internal/dbtest/foo.go", want: 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cache := astcache.New()
			source := "package foo\n\nfunc f() int { return 4242 }\n"
			if _, err := cache.Parse(testCase.path, []byte(source)); err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := NewMagicNumberAnalyzer().Analyze(&pass.Context{
				Syntax:       gofixture.Summaries(t, cache, testCase.path),
				ChangedFiles: []pass.FileChange{{Path: testCase.path, Extension: ".go"}},
			})
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}
