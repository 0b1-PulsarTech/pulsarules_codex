package simplification

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func legacyScanFile(
	src []byte, path string, lang language.Language, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	lines := strings.Split(string(src), "\n")
	spec := lang.Comments
	isComment := legacyScanComments(lines, spec)
	marker := markerSyntax(spec)
	for lineIdx := 0; lineIdx < len(lines); lineIdx++ {
		if !lexer.IsSimplificationMarker(lines[lineIdx], marker) {
			continue
		}
		blockEnd := lineIdx + 1
		for blockEnd < len(lines) && isComment[blockEnd] {
			blockEnd++
		}
		if !blockNamesUpgradePath(spec, lines[lineIdx:blockEnd]) {
			findings = append(findings, reporter.At(
				path,
				lineIdx+1,
				"simplification comment names no upgrade path",
				`add "Upgrade path: ..." or "revisit when ..." to the comment block`,
			))
		}
		lineIdx = blockEnd - 1
	}
	return findings
}

func legacyScanComments(lines []string, spec lexer.CommentSyntax) []bool {
	scanner := lexer.NewCommentScanner(spec)
	isComment := make([]bool, len(lines))
	for lineIdx, line := range lines {
		isComment[lineIdx] = scanner.IsCommentLine(line)
	}
	return isComment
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
	reporter := NewAnalyzer().reporter
	files := repoSources(t, func(path string) bool {
		return slices.Contains(exts, filepath.Ext(path))
	})
	for path, src := range files {
		ext := filepath.Ext(path)
		lang := language.ForExtension(ext)
		want := tuples(legacyScanFile(src, path, lang, reporter))
		got := tuples(scanFile(syntax.ScanComments(ext, src), path, lang, reporter))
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
