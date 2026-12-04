package blocksize

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func legacyScanFile(
	src []byte, fc pass.FileChange, spec lexer.CommentSyntax, bound limit,
) []finding.Finding {
	var findings []finding.Finding
	scanner := lexer.NewCommentScanner(spec)
	blockStart := 0
	blockLines := 0
	exempt := false
	flush := func() {
		if blockLines > bound.maxLines && !exempt {
			findings = append(findings, bound.reporter.At(
				fc.Path,
				blockStart,
				"comment block is "+strconv.Itoa(blockLines)+" lines, max "+
					strconv.Itoa(bound.maxLines),
				"split the comment or move the explanation into named functions/types",
			))
		}
		blockLines = 0
		exempt = false
	}
	lines := strings.Split(string(src), "\n")
	for idx := 0; idx < len(lines); idx++ {
		line := lines[idx]
		if span := legacyDirectiveSpan(scanner, lines[idx:], spec); span > 1 {
			idx += span - 1
			continue
		}
		if !scanner.IsCommentLine(line) {
			flush()
			continue
		}
		if lexer.IsMachineReadCommentLine(line) && !legacyOpensHandBlock(scanner, lines[idx:]) {
			continue
		}
		if blockLines == 0 {
			blockStart = idx + 1
			exempt = lexer.IsGeneratedMarkerLine(line) || lexer.IsSimplificationMarker(line, spec)
		}
		blockLines++
	}
	flush()
	return findings
}

func legacyDirectiveSpan(
	scanner *lexer.CommentScanner, lines []string, spec lexer.CommentSyntax,
) int {
	if scanner.InBlock() {
		return 0
	}
	span := lexer.ExemptHeaderSpan(lines)
	if span <= 1 {
		return span
	}
	probe := lexer.NewCommentScanner(spec)
	probe.IsCommentLine(lines[0])
	if !probe.InBlock() {
		return 0
	}
	for _, line := range lines[1:span] {
		probe.IsCommentLine(line)
	}
	if probe.InBlock() {
		return 0
	}
	return span
}

func legacyOpensHandBlock(scanner *lexer.CommentScanner, lines []string) bool {
	if !scanner.InBlock() {
		return false
	}
	trimmed := strings.TrimSpace(lines[0])
	for _, delim := range lexer.AnyCommentSyntax().Blocks {
		if rest, ok := strings.CutPrefix(trimmed, delim.Open); ok {
			_, after, closed := strings.Cut(rest, delim.Close)
			remainder := append([]string{strings.TrimSpace(after)}, lines[1:]...)
			return closed && lexer.ExemptHeaderSpan(remainder) == 0
		}
	}
	return false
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
	bound := limit{maxLines: 3, reporter: NewAnalyzer().reporter}
	files := repoSources(t, func(path string) bool {
		return slices.Contains(exts, filepath.Ext(path))
	})
	for path, src := range files {
		fc := pass.FileChange{Path: path, Extension: filepath.Ext(path)}
		spec := language.ForExtension(fc.Extension).Comments
		want := tuples(legacyScanFile(src, fc, spec, bound))
		got := tuples(scanFile(fc, syntax.ScanComments(fc.Extension, src), bound))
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
