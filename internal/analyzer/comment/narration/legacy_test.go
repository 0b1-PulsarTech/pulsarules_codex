package narration

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func legacyScanSegments(src, ext string) []segment {
	lang := language.ForExtension(ext)
	var segments []segment
	line, from := 1, 0
	for _, span := range language.ScanComments(ext, src) {
		line += strings.Count(src[from:span.Start], "\n")
		from = span.Start
		for _, part := range commentParts(src[span.Start:span.End], lang.Comments) {
			segments = append(segments, segment{line: line + part.row, text: part.text})
		}
	}
	return segments
}

func legacyFileSegments(file *ast.File, fset *token.FileSet) []segment {
	var segments []segment
	for _, group := range file.Comments {
		for _, comment := range group.List {
			firstLine := fset.Position(comment.Slash).Line
			if body, ok := strings.CutPrefix(comment.Text, "//"); ok {
				segments = append(segments, segment{line: firstLine, text: body})
				continue
			}
			body := strings.TrimSuffix(strings.TrimPrefix(comment.Text, "/*"), "*/")
			for offset, text := range strings.Split(body, "\n") {
				segments = append(segments, segment{line: firstLine + offset, text: text})
			}
		}
	}
	return segments
}

func legacyFindings(path string, src []byte) []finding.Finding {
	ext := filepath.Ext(path)
	segments := legacyScanSegments(string(src), ext)
	if ext == ".go" {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err == nil {
			segments = legacyFileSegments(file, fset)
		}
	}
	var findings []finding.Finding
	for _, block := range blocks(segments) {
		for _, found := range findHits(wordsOf(block), narrationPhrases()) {
			findings = append(findings, NewAnalyzer().reporter.At(
				path, found.line, "comment narrates history: \""+found.phrase+"\"", "x"))
		}
	}
	return findings
}

func tuples(findings []finding.Finding) []string {
	out := make([]string, 0, len(findings))
	for _, found := range findings {
		out = append(out, fmt.Sprintf("%d|%s", found.Line, found.Message))
	}
	return out
}

func TestOracle_LegacyMatchesComments(t *testing.T) {
	t.Parallel()

	exts := language.SourceExtensions()
	files := repoSources(t, func(path string) bool {
		return slices.Contains(exts, filepath.Ext(path))
	})
	for path, src := range files {
		fc := pass.FileChange{Path: path, Extension: filepath.Ext(path)}
		comments := syntax.ScanComments(fc.Extension, src)
		want := tuples(legacyFindings(path, src))
		got := tuples(scanFile(fc, NewAnalyzer().reporter, comments))
		if !slices.Equal(got, want) {
			t.Errorf("%s: comments path = %v, legacy = %v", path, got, want)
		}
	}
}

func repoSources(t *testing.T, keep func(path string) bool) map[string][]byte {
	t.Helper()

	files := map[string][]byte{}
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.IsDir() || !keep(path) {
			return nil
		}
		src, readErr := os.ReadFile(path)
		files[path] = src
		return readErr
	}
	if err := filepath.WalkDir("../../../..", walk); err != nil || len(files) < 500 {
		t.Fatalf("read %d files, err %v", len(files), err)
	}
	return files
}
