package corpustest

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type Corpus struct {
	Cache   *astcache.Cache
	Paths   []string
	Summary *syntax.Cache
}

func NewCorpus(t *testing.T, synthetic map[string]string) Corpus {
	t.Helper()

	contents, paths := syntheticFiles(synthetic)
	return build(t, contents, append(paths, repoGoFiles(t)...))
}

func NewSyntheticCorpus(t *testing.T, synthetic map[string]string) Corpus {
	t.Helper()

	// A repo-wide corpus costs hundreds of MB per call and exhausts a memory-capped scope.
	contents, paths := syntheticFiles(synthetic)
	return build(t, contents, paths)
}

func syntheticFiles(synthetic map[string]string) (map[string][]byte, []string) {
	contents := map[string][]byte{}
	paths := make([]string, 0, len(synthetic))
	for path, content := range synthetic {
		contents[path] = []byte(content)
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return contents, paths
}

func build(t *testing.T, contents map[string][]byte, paths []string) Corpus {
	t.Helper()

	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(paths))
	for _, path := range paths {
		content, ok := contents[path]
		if !ok {
			var readErr error
			if content, readErr = fs.ReadFile(
				os.DirFS(filepath.Dir(path)),
				filepath.Base(path),
			); readErr != nil {
				t.Fatalf("read %s: %v", path, readErr)
			}
			contents[path] = content
		}
		if _, parseErr := cache.Parse(path, content); parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		sources = append(
			sources,
			syntax.Source{Path: path, IsTest: strings.HasSuffix(path, "_test.go")},
		)
	}
	read := func(path string) ([]byte, bool) { return contents[path], true }
	summary := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{Sources: sources, Read: read, Module: func() string { return "" }},
	)
	return Corpus{Cache: cache, Paths: paths, Summary: summary}
}

func repoGoFiles(t *testing.T) []string {
	t.Helper()

	const minFiles = 100
	var paths []string
	walkErr := filepath.WalkDir(
		analyzerRoot(t),
		func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".go") {
				paths = append(paths, path)
			}
			return err
		},
	)
	if walkErr != nil {
		t.Fatalf("walk: %v", walkErr)
	}
	if len(paths) < minFiles {
		t.Fatalf("oracle corpus has %d files, want at least %d", len(paths), minFiles)
	}
	return paths
}

func analyzerRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for !strings.HasSuffix(filepath.ToSlash(dir), "/internal/analyzer") {
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("test is not under internal/analyzer")
		}
		dir = parent
	}
	return dir
}

func (corpus Corpus) Changes() []pass.FileChange {
	changes := make([]pass.FileChange, 0, len(corpus.Paths))
	for _, path := range corpus.Paths {
		changes = append(changes, pass.FileChange{
			Path: path, Extension: ".go", IsTest: strings.HasSuffix(path, "_test.go"),
		})
	}
	return changes
}

func (corpus Corpus) Context() *pass.Context {
	return &pass.Context{
		ASTCache: corpus.Cache, Syntax: corpus.Summary, ChangedFiles: corpus.Changes(),
	}
}

func Tuples(findings []finding.Finding) []string {
	tuples := make([]string, 0, len(findings))
	for _, hit := range findings {
		tuples = append(tuples, fmt.Sprintf(
			"%s|%s|%s|%d|%v|%s|%s", hit.AnalyzerID, hit.RuleID, hit.File, hit.Line,
			hit.Severity, hit.Message, hit.Suggestion,
		))
	}
	slices.SortFunc(tuples, cmp.Compare[string])
	return tuples
}

func RequireSame(t *testing.T, legacy, current []finding.Finding) {
	t.Helper()

	if len(legacy) == 0 {
		t.Fatal("oracle corpus yields no legacy findings; the comparison proves nothing")
	}
	if !slices.Equal(Tuples(legacy), Tuples(current)) {
		t.Fatalf("IR findings differ from the go/ast walk:\nlegacy %q\ncurrent %q",
			Tuples(legacy), Tuples(current))
	}
}
