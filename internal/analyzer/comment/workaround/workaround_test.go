package workaround

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type scanCase struct {
	name   string
	ext    string
	src    string
	expect int
}

func scanSource(ext, src string, phrases []string) []finding.Finding {
	fc := pass.FileChange{Path: "f" + ext, Extension: ext}
	reporter := NewAnalyzer().reporter
	cfg := settings{phrases: phrases, reasons: defaultReasons()}
	return scanFile(fc, reporter, cfg, syntax.ScanComments(ext, []byte(src)))
}

func TestScanFile_Languages(t *testing.T) {
	t.Parallel()

	testCases := []scanCase{
		{"go line", ".go", "package p\n\n// for now we skip it\nvar x = 1\n", 1},
		{"go trailing", ".go", "package p\n\nvar x = 1 // temporary\n", 1},
		{"go block", ".go", "package p\n\n/* quick fix */\nvar x = 1\n", 1},
		{"ts line", ".ts", "const x = 1; // workaround for the api\n", 1},
		{"ts block", ".ts", "/* do not remove */\nconst x = 1;\n", 1},
		{"svelte html", ".svelte", "<!-- hack to keep layout -->\n<p>a</p>\n", 1},
		{
			"svelte script",
			".svelte",
			"<script>\n// too risky to change\nlet x = 1;\n</script>\n",
			1,
		},
		{"dart", ".dart", "// fine for now\nvar x = 1;\n", 1},
		{"python", ".py", "x = 1  # for now a list\n", 1},
		{"python own line", ".py", "# don't touch this\nx = 1\n", 1},
		{"plain comment", ".go", "package p\n\n// clean code\nvar x = 1\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := scanSource(testCase.ext, testCase.src, defaultPhrases())
			if len(got) != testCase.expect {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestScanFile_Exemptions(t *testing.T) {
	t.Parallel()

	testCases := []scanCase{
		{
			"written reason",
			".go",
			"package p\n\n// workaround because the client drops the header\n",
			0,
		},
		{
			"reason on the next line",
			".ts",
			"// hack, the order matters:\n// otherwise the panel paints twice\n",
			0,
		},
		{"reason label", ".py", "# temporary. Reason: the feed sends no total\n", 0},
		{"reason too short", ".go", "package p\n\n// hack because of it\n", 1},
		{"reason that is only an id", ".go", "package p\n\n// hack because of ACME-42\n", 1},
		{"an end date is not a reason", ".go", "package p\n\n// hack until the loader moves\n", 1},
		{"tracker id", ".go", "package p\n\n// temporary, see PRUL-106\nvar x = 1\n", 1},
		{
			"tracker id on the next line",
			".go",
			"package p\n\n// workaround\n// tracked in ACME-42\n",
			1,
		},
		{"hash issue number", ".ts", "// hack, fixes #123\nconst x = 1;\n", 1},
		{"simplification marker", ".go", "package p\n\n// simplification: for now one pass\n", 0},
		{
			"simplification block",
			".go",
			"package p\n\n// simplification: flat\n// temporary until we scale\n",
			0,
		},
		{"python simplification", ".py", "# simplification: for now a list\n", 0},
		{"nolint directive", ".go", "package p\n\nvar x = 1 //nolint:gosec // temporary\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := scanSource(testCase.ext, testCase.src, defaultPhrases())
			if len(got) != testCase.expect {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestScanFile_FalsePositiveGuards(t *testing.T) {
	t.Parallel()

	testCases := []scanCase{
		{"hackathon", ".go", "package p\n\n// the hackathon winner\n", 0},
		{"hacker", ".go", "package p\n\n// a hacker view\n", 0},
		{"identifier camel", ".go", "package p\n\n// set isHack first\n", 0},
		{"identifier snake", ".py", "# the temporary_dir field\n", 0},
		{"code span", ".go", "package p\n\n// the `hack` option and `for now` flag\n", 0},
		{"string literal", ".go", "package p\n\nvar x = \"for now\"\n", 0},
		{"lowercase important", ".go", "package p\n\n// important: reads the cache\n", 0},
		{"important without colon", ".go", "package p\n\n// IMPORTANT things\n", 0},
		{
			"license header",
			".go",
			"// Copyright acme\n// IMPORTANT: licensed under MIT\npackage p\n",
			0,
		},
		{"important flagged", ".go", "package p\n\n// IMPORTANT: keep this order\n", 1},
		{"temporary directory", ".go", "package p\n\n// writes to a temporary directory\n", 0},
		{"temporary scope", ".ts", "// builds the temporary scope for the call\n", 0},
		{"temporary at clause end", ".go", "package p\n\n// this is temporary.\n", 1},
		{"temporary fix", ".go", "package p\n\n// a temporary fix for the loader\n", 1},
		{"temporary solution", ".py", "# temporary solution\n", 1},
		{"one finding per hit line", ".go", "package p\n\n// hack\n// temporary\n", 2},
		{"until we loop", ".go", "package p\n\n// read until we see EOF\n", 0},
		{"until we protocol", ".go", "package p\n\n// wait until we have a reply\n", 0},
		{"temporary adjective list", ".go", "package p\n\n// a temporary, in-memory buffer\n", 0},
		{"temporary adjective capital", ".go", "package p\n\n// Temporary, pooled buffers\n", 0},
		{"temporary clause end", ".go", "package p\n\n// it is temporary: remove it later\n", 1},
		{
			"temporary adjective across lines",
			".go",
			"package p\n\n// the temporary\n// buffer is pooled\n",
			0,
		},
		{
			"temporary fix across lines",
			".go",
			"package p\n\n// a temporary\n// fix for the loader\n",
			1,
		},
		{
			"tracker after the phrase run",
			".go",
			"package p\n\n// for now\n// we skip it\n// see ACME-7\n",
			1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := scanSource(testCase.ext, testCase.src, defaultPhrases())
			if len(got) != testCase.expect {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestScanFile_MessageAndLine(t *testing.T) {
	t.Parallel()

	got := scanSource(".go", "package p\n\n// ok\n// a quick fix here\n", defaultPhrases())
	if len(got) != 1 || got[0].Line != 4 {
		t.Fatalf("findings = %+v, want one on line 4", got)
	}
	if got[0].Message != "comment justifies a workaround: \"quick fix\"" {
		t.Fatalf("message = %q", got[0].Message)
	}
	const suggestion = "fix the root cause, or encode the constraint as a type, test or lint; " +
		"a workaround that has to stay says why in words (\"because ...\")"
	if got[0].Suggestion != suggestion {
		t.Fatalf("suggestion = %q", got[0].Suggestion)
	}
}

func TestScanFile_CustomPhrases(t *testing.T) {
	t.Parallel()

	src := "package p\n\n// stopgap\n// temporary\n"
	got := scanSource(".go", src, []string{"stopgap"})
	if len(got) != 1 || got[0].Line != 3 {
		t.Fatalf("findings = %+v, want one on line 3", got)
	}
}

type analyzeCase struct {
	name      string
	file      string
	content   string
	generated bool
	config    *pass.AnalysisConfig
	expect    int
}

func analyze(t *testing.T, testCase analyzeCase) int {
	t.Helper()

	dir := t.TempDir()
	name := testCase.file
	if err := os.WriteFile(filepath.Join(dir, name), []byte(testCase.content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	provider := source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs()))
	corpus := syntax.Corpus{Root: dir, Sources: []syntax.Source{{Path: name}}, Read: provider.Read}
	ctx := &pass.Context{
		ProjectDir: dir, Config: testCase.config, Sources: provider,
		Syntax: syntax.NewCache(nil, corpus),
		ChangedFiles: []pass.FileChange{
			{Path: name, Extension: filepath.Ext(name), Generated: testCase.generated},
		},
	}
	return len(NewAnalyzer().Analyze(ctx))
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	body := "package foo\n\n// temporary\nfunc bar() {}\n"
	custom := &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: map[string]any{"phrases": []string{"stopgap"}}},
	}}
	testCases := []analyzeCase{
		{"go file", "a.go", body, false, nil, 1},
		{"generated file", "a.go", body, true, nil, 0},
		{"unregistered extension", "a.xyz", body, false, nil, 0},
		{"custom phrases replace defaults", "a.go", body, false, custom, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(t, testCase)
			if got != testCase.expect {
				t.Fatalf("findings = %d, want %d", got, testCase.expect)
			}
		})
	}
}

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %q", problems)
	}
	if !slices.Equal(got.phrases, defaultPhrases()) {
		t.Fatalf("phrases = %q", got.phrases)
	}
	if !slices.Equal(got.reasons, defaultReasons()) {
		t.Fatalf("reasons = %q", got.reasons)
	}
	desc := Describe()
	want := []string{pass.ParamExtensions, "phrases", "reasons"}
	if names := desc.ParamNames(); !slices.Equal(names, want) {
		t.Fatalf("params = %q", names)
	}
	if desc.Rule != "comments" || desc.Severity != "warning" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
