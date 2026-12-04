package narration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type scanCase struct {
	name   string
	ext    string
	src    string
	expect int
}

func scanSource(src []byte, fc pass.FileChange) []finding.Finding {
	return scanFile(fc, NewAnalyzer().reporter, syntax.ScanComments(fc.Extension, src))
}

func segmentsFor(src, ext string) []segment {
	comments := syntax.ScanComments(ext, []byte(src))
	return segmentsOf(comments, language.ForExtension(ext).Comments)
}

func contextFor(dir string, config *pass.AnalysisConfig, paths ...string) *pass.Context {
	provider := source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs()))
	sources := make([]syntax.Source, 0, len(paths))
	changed := make([]pass.FileChange, 0, len(paths))
	for _, path := range paths {
		sources = append(sources, syntax.Source{Path: path})
		changed = append(changed, pass.FileChange{Path: path, Extension: filepath.Ext(path)})
	}
	corpus := syntax.Corpus{Root: dir, Sources: sources, Read: provider.Read}
	return &pass.Context{
		ProjectDir:   dir,
		Config:       config,
		Sources:      provider,
		Syntax:       syntax.NewCache(nil, corpus),
		ChangedFiles: changed,
	}
}

func runScan(t *testing.T, testCase scanCase) {
	t.Helper()
	src := testCase.src
	if testCase.ext == "go" {
		src = "package p\n\nfunc f() {\n" + src + "}\n"
	}
	fc := pass.FileChange{Path: "f", Extension: "." + testCase.ext}
	got := scanSource([]byte(src), fc)
	if len(got) != testCase.expect {
		t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.expect, got)
	}
}

func TestScanFileUnparsableGo(t *testing.T) {
	t.Parallel()

	fc := pass.FileChange{Path: "f.go", Extension: ".go"}
	got := scanSource([]byte("// used to be a loop\nfunc ("), fc)
	if len(got) != 1 || got[0].Line != 1 {
		t.Fatalf("findings = %+v, want one on line 1", got)
	}
}

func TestScanFileUnparsableGoFallback(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		src    string
		expect int
	}{
		{"raw string hides a comment", "x := `// used to be`\nfunc (", 0},
		{"real comment after a raw string", "x := `a` // used to be\nfunc (", 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fc := pass.FileChange{Path: "f.go", Extension: ".go"}
			got := scanSource([]byte(testCase.src), fc)
			if len(got) != testCase.expect {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestScanFileSplitPhraseLine(t *testing.T) {
	t.Parallel()

	fc := pass.FileChange{Path: "f.go", Extension: ".go"}
	src := "package p\n\n// the guard was\n// replaced by a check\n"
	got := scanSource([]byte(src), fc)
	if len(got) != 1 || got[0].Line != 3 {
		t.Fatalf("findings = %+v, want one on line 3", got)
	}
}

func TestScanFileMessageNamesPhrase(t *testing.T) {
	t.Parallel()

	fc := pass.FileChange{Path: "f.go", Extension: ".go"}
	src := "package p\n\n// we never ever used to retry\n"
	got := scanSource([]byte(src), fc)
	want := "comment narrates history: \"never ever used to retry\""
	if len(got) != 1 || got[0].Message != want {
		t.Fatalf("findings = %+v, want one with message %q", got, want)
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		file   string
		expect int
	}{
		{"go file", "a.go", 1},
		{"unregistered extension", "a.xyz", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			content := []byte("package foo\n\n// used to be a loop\nfunc bar() {}\n")
			if err := os.WriteFile(filepath.Join(dir, testCase.file), content, 0o644); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			got := NewAnalyzer().Analyze(contextFor(dir, nil, testCase.file))
			if len(got) != testCase.expect {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestHistoryNarration_ConfiguredUnknownExtensionSkipped(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	content := "// simplification: x\n// used to be a loop\n" + strings.Repeat("// line\n", 40)
	if err := os.WriteFile(filepath.Join(dir, "a.xml"), []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	config := &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		"history-narration": {
			Enabled: true,
			Params:  map[string]any{"extensions": []string{".xml"}},
		},
	}}
	got := NewAnalyzer().Analyze(contextFor(dir, config, "a.xml"))
	if len(got) != 0 {
		t.Fatalf("got %d findings for an unknown language, want 0: %+v", len(got), got)
	}
}
