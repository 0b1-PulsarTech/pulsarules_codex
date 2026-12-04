package simplification

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type analyzeCase struct {
	name    string
	file    string
	content string
	wantLen int
}

func contextFor(dir string, config *pass.AnalysisConfig, paths ...string) *pass.Context {
	provider := source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs()))
	sources := make([]syntax.Source, 0, len(paths))
	changed := make([]pass.FileChange, 0, len(paths))
	for _, path := range paths {
		sources = append(sources, syntax.Source{Path: path})
		changed = append(changed, pass.FileChange{Path: path, Extension: filepath.Ext(path)})
	}
	return &pass.Context{
		ProjectDir: dir,
		Config:     config,
		Sources:    provider,
		Syntax: syntax.NewCache(
			nil, syntax.Corpus{Root: dir, Sources: sources, Read: provider.Read},
		),
		ChangedFiles: changed,
	}
}

func analyzeFile(
	t *testing.T, path, content string, config *pass.AnalysisConfig,
) []string {
	t.Helper()

	dir := t.TempDir()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	found := NewAnalyzer().Analyze(contextFor(dir, config, path))
	messages := make([]string, 0, len(found))
	for _, each := range found {
		messages = append(messages, each.Message)
	}
	return messages
}

func analyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			"upgrade path label on the marker line", "same_line_upgrade_path.go",
			"package foo\n\n" +
				"// simplification: skip the rare case. " +
				"Upgrade path: handle it once seen twice.\n" +
				"func f() {}\n",
			0,
		},
		{
			"revisit when label on the marker line", "revisit_when.go",
			"package foo\n\n" +
				"// simplification: skip the rare case; revisit when it shows up twice.\n" +
				"func f() {}\n",
			0,
		},
		{
			"no label at all fires", "no_label.go",
			"package foo\n\n" +
				"// simplification: skip the rare case because it never happens in practice.\n" +
				"func f() {}\n",
			1,
		},
		{
			"upgrade path label on a later block line", "later_line.go",
			"package foo\n\n" +
				"// simplification: skip the rare case, which is ample signal for now.\n" +
				"// This keeps the function small.\n" +
				"// Upgrade path: handle it once the rare case is seen twice.\n" +
				"func f() {}\n",
			0,
		},
		{
			"no marker at all", "no_marker.go",
			"package foo\n\n// f does a thing.\nfunc f() {}\n",
			0,
		},
		{
			"word simplification in prose, not a marker", "prose_mention.go",
			"package foo\n\n" +
				"// f applies a simplification the caller already validated, nothing more.\n" +
				"func f() {}\n",
			0,
		},
		{
			"html comment marker with no label fires", "page.html",
			"<!-- simplification: skip the rare case -->\n<p>a</p>\n",
			1,
		},
		{
			"lua block marker is not a line marker", "block.lua",
			"--[[ simplification: skip the rare case ]]\nlocal a = 1\n",
			0,
		},
	}
}

func blockAnalyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			"block comment marker is not a line marker", "block_marker.go",
			"package foo\n\n/* simplification: skip the rare case. */\nfunc f() {}\n",
			0,
		},
		{
			"block comment marker with a label is not a line marker", "block_label.go",
			"package foo\n\n/* simplification: skip the rare case.\n" +
				" * Upgrade path: handle it once seen twice.\n */\nfunc f() {}\n",
			0,
		},
		{
			"no label fires in a clike file too", "no_label.dart",
			"class Foo {\n" +
				"  // simplification: skip the rare case because it never happens in practice.\n" +
				"  void f() {}\n" +
				"}\n",
			1,
		},
		{
			"marker inside a raw string is data", "raw_string.go",
			"package foo\n\nvar src = `\n// simplification: skip the rare case\n`\n",
			0,
		},
		{
			"python hash marker with no label fires", "no_label.py",
			"# simplification: skip the rare case\nx = 1\n",
			1,
		},
		{
			"unknown language is skipped", "notes.json",
			`{"simplification": "not code"}`,
			0,
		},
		{
			"testdata fixture is skipped",
			"testdata/no_label.go",
			"package fixture\n\n// simplification: skip the rare case because it is rare.\nfunc f() {}\n",
			0,
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(analyzeCases(), blockAnalyzeCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeFile(t, testCase.file, testCase.content, nil)
			if len(got) != testCase.wantLen {
				t.Fatalf("got %d findings, want %d: %+v", len(got), testCase.wantLen, got)
			}
		})
	}
}

func TestAnalyze_NoSyntaxCache(t *testing.T) {
	t.Parallel()

	got := NewAnalyzer().Analyze(
		&pass.Context{ChangedFiles: []pass.FileChange{{Path: "x.go", Extension: ".go"}}},
	)
	if got != nil {
		t.Fatalf("expected nil findings with no syntax cache, got %+v", got)
	}
}

func TestAnalyze_NonexistentFileSkipped(t *testing.T) {
	t.Parallel()

	got := NewAnalyzer().Analyze(contextFor(t.TempDir(), nil, "gone.go"))
	if got != nil {
		t.Fatalf("expected nil findings for a nonexistent file, got %+v", got)
	}
}

func TestBlockNamesUpgradePath_Wrapped(t *testing.T) {
	t.Parallel()

	lang := language.ForExtension(".go")
	testCases := []struct {
		name  string
		lines []string
		want  bool
	}{
		{"label on one line", []string{"// simplification: x", "// Upgrade path: do y"}, true},
		{
			"label wrapped by golines",
			[]string{"// simplification: x. Upgrade", "// path: do y"},
			true,
		},
		{
			"revisit-when wrapped",
			[]string{"// simplification: x, revisit", "// when y ships"},
			true,
		},
		{"no label at all", []string{"// simplification: x", "// and nothing else"}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := blockNamesUpgradePath(lang.Comments, testCase.lines); got != testCase.want {
				t.Errorf(
					"blockNamesUpgradePath(%q) = %v, want %v",
					testCase.lines,
					got,
					testCase.want,
				)
			}
		})
	}
}

func TestMarkerSyntax(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ext  string
		want []string
	}{
		{"go line prefix", ".go", []string{"//"}},
		{"python hash", ".py", []string{"#"}},
		{"sql dashes first", ".sql", []string{"--"}},
		{"html falls back to the block opener", ".html", []string{"<!--"}},
		{"unknown language has no marker and no panic", ".xml", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := markerSyntax(language.ForExtension(testCase.ext).Comments)
			if !slices.Equal(got.Line, testCase.want) || len(got.Blocks) != 0 {
				t.Fatalf("markerSyntax(%s) = %+v, want line %q", testCase.ext, got, testCase.want)
			}
		})
	}
}

func TestSimplificationPath_ConfiguredUnknownExtensionSkipped(t *testing.T) {
	t.Parallel()

	content := "// simplification: x\n// used to be a loop\n" + strings.Repeat("// line\n", 40)
	config := &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		"simplification-path": {
			Enabled: true,
			Params:  map[string]any{"extensions": []string{".xml"}},
		},
	}}
	got := analyzeFile(t, "a.xml", content, config)
	if len(got) != 0 {
		t.Fatalf("got %d findings for an unknown language, want 0: %+v", len(got), got)
	}
}
