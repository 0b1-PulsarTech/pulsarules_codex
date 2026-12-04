package banner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func legacyLeadingCommentLine(extension string, src []byte) (int, bool) {
	lang := language.ForExtension(extension)
	lines := strings.Split(string(lexer.TrimBOM(src)), "\n")
	var skip func(string) bool
	if isScript(lang.ID) {
		skip = isToolPragma
	}
	if lang.ID == language.Dockerfile {
		skip = isParserDirective
	}
	pos, ok := firstContentLine(lines, skip)
	if !ok {
		return 0, false
	}
	if lang.ID == language.JavaScript {
		offset, exempt := annotationBannerLine(lines[pos:])
		if exempt {
			return 0, false
		}
		if offset > 0 {
			return pos + offset + 1, true
		}
	}
	return pos + 1, legacyIsComment(lang, lines[pos])
}

func legacyIsComment(lang language.Language, line string) bool {
	switch lang.ID {
	case language.Svelte, language.Vue:
		return strings.HasPrefix(strings.TrimSpace(line), "<!--")
	}
	scanner := lexer.NewCommentScanner(lang.Comments)
	return scanner.IsCommentLine(line) && !lang.IsPackageClause(line)
}

func TestOracle_LegacyMatchesComments(t *testing.T) {
	t.Parallel()

	exts := defaultExtensions()
	files := repoSources(t, func(path string) bool {
		return slices.Contains(exts, language.Extension(path))
	})
	for path, src := range files {
		ext := language.Extension(path)
		wantLine, wantOK := legacyLeadingCommentLine(ext, src)
		gotLine, gotOK := leadingCommentLine(ext, src, syntax.ScanComments(ext, src))
		if gotLine != wantLine || gotOK != wantOK {
			t.Errorf("%s: got %s, legacy %s", path,
				fmt.Sprint(gotLine, gotOK), fmt.Sprint(wantLine, wantOK))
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
