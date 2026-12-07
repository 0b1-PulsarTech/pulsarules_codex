package cliexit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func parse(t *testing.T, path, source string) (*astcache.Cache, pass.FileChange) {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	return cache, pass.FileChange{Path: path, Extension: ".go"}
}

func exitSource(call string) string {
	return "package main\nimport \"os\"\nfunc main() {\n\t" + call + "\n}\n"
}

func importSource(imports, body string) string {
	return "package main\n" + imports + "\nfunc main() {\n" + body + "\n}\n"
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	allowed := map[int]bool{0: true, 1: true, 2: true}
	otherOS := "package main\nimport os \"example.test/os\"\n" +
		"func main() {\n\tos.Exit(3)\n}\n"
	testCases := []struct {
		name    string
		source  string
		allowed map[int]bool
		want    int
	}{
		{"code 3 is flagged", exitSource("os.Exit(3)"), allowed, 1},
		{"code 1 is allowed", exitSource("os.Exit(1)"), allowed, 0},
		{"code 0 is allowed", exitSource("os.Exit(0)"), allowed, 0},
		{"hex literal is read", exitSource("os.Exit(0x7)"), allowed, 1},
		{"non-literal is skipped", exitSource("os.Exit(run())"), allowed, 0},
		{"huge literal is skipped", exitSource("os.Exit(99999999999)"), allowed, 0},
		{"custom allowed set", exitSource("os.Exit(3)"), map[int]bool{3: true}, 0},
		{"other package is skipped", otherOS, allowed, 0},
		{"negative literal is flagged", exitSource("os.Exit(-1)"), allowed, 1},
		{"unary plus is read", exitSource("os.Exit(+2)"), allowed, 0},
		{"hex 0x2 is allowed", exitSource("os.Exit(0x2)"), allowed, 0},
		{"octal 0o2 is allowed", exitSource("os.Exit(0o2)"), allowed, 0},
		{"underscore 1_0 is flagged", exitSource("os.Exit(1_0)"), allowed, 1},
		{"no argument is skipped", exitSource("os.Exit()"), allowed, 0},
		{"two arguments are skipped", exitSource("os.Exit(3, 4)"), allowed, 0},
		{
			"named const is skipped",
			importSource("import \"os\"\nconst codeBusy = 3", "os.Exit(codeBusy)"),
			allowed, 0,
		},
		{
			"aliased import is flagged",
			importSource("import o \"os\"", "o.Exit(3)"), allowed, 1,
		},
		{"dot import is flagged", importSource("import . \"os\"", "Exit(3)"), allowed, 1},
		{
			"shadowed os is skipped",
			importSource("import \"os\"", "os := other{}\n\tos.Exit(3)"), allowed, 0,
		},
		{
			"syscall exit is flagged",
			importSource("import \"syscall\"", "syscall.Exit(3)"), allowed, 1,
		},
		{
			"syscall allowed code",
			importSource("import \"syscall\"", "syscall.Exit(1)"), allowed, 0,
		},
		{"two bad exits", exitSource("os.Exit(3)\n\tos.Exit(4)"), allowed, 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cache, fc := parse(t, "cmd/x/main.go", testCase.source)
			file, ok := summaries(cache, fc.Path).Get(fc.Path)
			if !ok {
				t.Fatal("no summary")
			}
			got := NewAnalyzer().checkFile(fc, file, testCase.allowed)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func allowedParam(value any) pass.ParamSet {
	return pass.ParamSet{"allowed": value}
}

func analyze(
	t *testing.T, fc pass.FileChange, call string, params pass.ParamSet,
) []finding.Finding {
	t.Helper()

	cache, parsed := parse(t, fc.Path, exitSource(call))
	fc.Extension = parsed.Extension
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:       summaries(cache, fc.Path),
		ChangedFiles: []pass.FileChange{fc},
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	})
}

func summaries(cache *astcache.Cache, path string) *syntax.Cache {
	read := func(string) ([]byte, bool) { return nil, true }
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		change pass.FileChange
		params pass.ParamSet
		want   int
	}{
		{
			"generated file is skipped",
			pass.FileChange{Path: "cmd/x/gen.go", Generated: true},
			nil,
			0,
		},
		{"cmd file is checked", pass.FileChange{Path: "cmd/x/main.go"}, nil, 1},
		{"outside paths is skipped", pass.FileChange{Path: "internal/x/main.go"}, nil, 0},
		{"test file is skipped", pass.FileChange{Path: "cmd/x/main_test.go", IsTest: true}, nil, 0},
		{"test support tree is skipped", pass.FileChange{Path: "cmd/x/testutil/main.go"}, nil, 0},
		{
			"custom paths",
			pass.FileChange{Path: "tools/x/main.go"},
			pass.ParamSet{"paths": []any{"tools/**"}},
			1,
		},
		{
			"bad glob is reported",
			pass.FileChange{Path: "cmd/x/main.go"},
			pass.ParamSet{"paths": []any{"cmd/[x"}},
			1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyze(t, testCase.change, "os.Exit(3)", testCase.params)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestAnalyze_Allowed(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		call   string
		params pass.ParamSet
		want   int
		text   string
	}{
		{"yaml ints", "os.Exit(3)", allowedParam([]any{3}), 0, ""},
		{"yaml float", "os.Exit(3)", allowedParam([]any{3.0}), 0, ""},
		{"int slice", "os.Exit(3)", allowedParam([]int{3}), 0, ""},
		{"int64 slice", "os.Exit(3)", allowedParam([]int64{3}), 0, ""},
		{"int64 item", "os.Exit(3)", allowedParam([]any{int64(3)}), 0, ""},
		{"string item", "os.Exit(3)", allowedParam([]any{"3"}), 0, ""},
		{"string slice", "os.Exit(3)", allowedParam([]string{" 3"}), 0, ""},
		{"comma string", "os.Exit(3)", allowedParam("0, 1,2,3"), 0, ""},
		{"scalar int", "os.Exit(3)", allowedParam(3), 0, ""},
		{"scalar string", "os.Exit(3)", allowedParam("3"), 0, ""},
		{"empty list allows nothing", "os.Exit(0)", allowedParam([]any{}), 1, ""},
		{"empty string allows nothing", "os.Exit(1)", allowedParam(""), 1, ""},
		{"fraction is reported", "os.Exit(3)", allowedParam([]any{3.5}), 2, "3.5"},
		{"bad string is reported", "os.Exit(3)", allowedParam([]any{"x"}), 2, `"x"`},
		{"bad comma entry is reported", "os.Exit(3)", allowedParam("0,x"), 2, `"x"`},
		{"wrong type is reported", "os.Exit(3)", allowedParam(true), 2, "true"},
		{"bad item type is reported", "os.Exit(3)", allowedParam([]any{true}), 2, "true"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyze(
				t, pass.FileChange{Path: "cmd/x/main.go"}, testCase.call, testCase.params,
			)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
			if testCase.text != "" && !strings.Contains(fmt.Sprint(got), testCase.text) {
				t.Fatalf("no finding names %s: %v", testCase.text, got)
			}
		})
	}
}

func TestAnalyze_BadGlobWithoutChangedFiles(t *testing.T) {
	t.Parallel()

	ctx := &pass.Context{
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: pass.ParamSet{"paths": []any{"cmd/[x"}}},
		}},
	}
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func TestAnalyze_NoCache(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}
