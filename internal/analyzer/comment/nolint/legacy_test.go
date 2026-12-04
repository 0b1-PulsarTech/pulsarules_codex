package nolint

import (
	"fmt"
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
)

func legacyProblem(comment string) string {
	const directive = "//nolint"

	rest, ok := strings.CutPrefix(comment, directive)
	if !ok {
		return ""
	}
	if rest != "" && rest[0] != ':' && rest[0] != ' ' && rest[0] != '\t' {
		return ""
	}
	names, ok := strings.CutPrefix(rest, ":")
	if !ok {
		return "bare //nolint names no linter"
	}
	spec, reason, _ := strings.Cut(names, "//")
	spec = strings.TrimSpace(spec)
	for name := range strings.SplitSeq(spec, ",") {
		switch strings.TrimSpace(name) {
		case "":
			return "bare //nolint names no linter"
		case "all":
			return "//nolint:all disables every linter"
		}
	}
	if strings.TrimSpace(reason) == "" {
		return directive + ":" + spec + " has no reason after a second //"
	}
	return ""
}

func legacyTuples(path string, src []byte) []string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil
	}
	var tuples []string
	for _, group := range file.Comments {
		for _, comment := range group.List {
			message := legacyProblem(comment.Text)
			if message == "" {
				continue
			}
			tuples = append(tuples, fmt.Sprintf("%s|%d|%s", path,
				fset.Position(comment.Slash).Line, message))
		}
	}
	return tuples
}

func irTuples(path string, src []byte) []string {
	found := NewAnalyzer().Analyze(&pass.Context{
		Syntax:       lexed(path, src),
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
	})
	return tuplesOf(found)
}

func tuplesOf(found []finding.Finding) []string {
	tuples := make([]string, 0, len(found))
	for _, item := range found {
		tuples = append(tuples, fmt.Sprintf("%s|%d|%s", item.File, item.Line, item.Message))
	}
	return tuples
}

func corpus(t *testing.T) map[string][]byte {
	t.Helper()

	files := map[string][]byte{
		"bad_one.go": []byte("package a\n\n//nolint\nfunc a() {}\n\nvar x = 1 //nolint:unused\n"),
		"bad_two.go": []byte("package a\n\n/* //nolint */\n//nolint:all // why\nfunc b() {}\n"),
	}
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skipped := []string{".git", "testdata", "generated"}
		if entry.IsDir() && slices.Contains(skipped, entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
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

func TestOracle_LegacyMatchesIR(t *testing.T) {
	t.Parallel()

	total := 0
	for path, src := range corpus(t) {
		want := legacyTuples(path, src)
		if got := irTuples(path, src); !slices.Equal(got, want) {
			t.Errorf("%s: ir = %v, legacy = %v", path, got, want)
		}
		total += len(want)
	}
	if total == 0 {
		t.Fatal("the corpus produced no findings")
	}
}
