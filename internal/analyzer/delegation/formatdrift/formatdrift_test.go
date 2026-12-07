package formatdrift

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func stub(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("stub formatters are shell scripts")
	}
	path := filepath.Join(t.TempDir(), "gofmt")
	script := "#!/bin/sh\nfor last; do :; done\n" + body + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	return path
}

var realDart string

var realRuff string

var realBiome string

func TestMain(m *testing.M) {
	vcstest.Scrub()
	realDart, _ = exec.LookPath("dart")
	realRuff, _ = exec.LookPath("ruff")
	realBiome, _ = exec.LookPath("biome")
	dir, err := os.MkdirTemp("", "formatdrift-stubs-*")
	if err != nil {
		panic(err)
	}
	scripts := map[string]string{
		"gofumpt": `grep -q BAD "$last" && echo "$last"; exit 0`,
		"ruff":    `grep -q BAD "$last" && echo "$last"; exit 0`,
		"dart":    `grep -q BAD "$last" && echo "Changed $last"; exit 0`,
		"gofmt":   `[ -f go.mod ] && grep -q '^module acme' go.mod || echo "$last"; exit 0`,
	}
	for name, body := range scripts {
		script := "#!/bin/sh\nfor last; do :; done\n" + body + "\n"
		if err = os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
			panic(err)
		}
	}
	original := os.Getenv("PATH")
	_ = os.Setenv("PATH", dir+":/usr/bin:/bin")
	code := m.Run()
	_ = os.Setenv("PATH", original)
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func newContext(files map[string]string, params pass.ParamSet) *pass.Context {
	system := fstest.MapFS{}
	changed := make([]pass.FileChange, 0, len(files))
	for name, text := range files {
		system[name] = &fstest.MapFile{Data: []byte(text)}
		changed = append(changed, pass.FileChange{
			Path: name, Extension: filepath.Ext(name), Generated: name == "gen.go",
		})
	}
	return &pass.Context{
		ChangedFiles: changed,
		Sources:      source.NewFSProvider(system, "", source.SkipSet{}),
		Config: &pass.AnalysisConfig{
			Analyzers: map[string]pass.AnalyzerConfig{ID: {Enabled: true, Params: params}},
		},
	}
}

type analyzeCase struct {
	name         string
	files        map[string]string
	params       pass.ParamSet
	wantFiles    []string
	wantSeverity finding.Severity
	wantMissing  string
	wantRun      []finding.Unavailable
}

func analyzeCases(t *testing.T) []analyzeCase {
	t.Helper()
	return slices.Concat(idleCases(t), moduleCases(), dartCases(), ruffCases())
}

func idleCases(t *testing.T) []analyzeCase {
	t.Helper()
	pwned := filepath.Join(t.TempDir(), "pwned")
	lister := pass.ParamSet{ParamFormatters: []string{"gofumpt"}}
	return []analyzeCase{
		{
			name:   "no changed go file",
			files:  map[string]string{"a.md": "BAD"},
			params: lister,
		},
		{
			name:         "drifted file is an error",
			files:        map[string]string{"a.go": "BAD\n", "b.go": "fine\n"},
			params:       lister,
			wantFiles:    []string{"a.go"},
			wantSeverity: finding.SeverityError,
		},
		{
			name:   "clean files and generated files are quiet",
			files:  map[string]string{"a.go": "fine\n", "gen.go": "BAD\n"},
			params: lister,
		},
		{
			name:   "no formatters is idle",
			files:  map[string]string{"a.go": "BAD\n"},
			params: pass.ParamSet{},
		},
		{
			name:    "missing binary is a status, not a finding",
			files:   map[string]string{"a.go": "x\n", "b.go": "y\n"},
			params:  pass.ParamSet{ParamFormatters: []string{"golines"}},
			wantRun: []finding.Unavailable{{Analyzer: ID, Reason: "binary not found: golines"}},
		},
		{
			name:         "tracked commands key is a config error and runs nothing",
			files:        map[string]string{"a.go": "x\n"},
			params:       pass.ParamSet{"commands": []string{"touch " + pwned}},
			wantFiles:    []string{""},
			wantSeverity: finding.SeverityError,
			wantMissing:  pwned,
		},
		{
			name:         "name with arguments is rejected",
			files:        map[string]string{"a.go": "BAD\n"},
			params:       pass.ParamSet{ParamFormatters: []string{"golines --base-formatter=bash"}},
			wantFiles:    []string{""},
			wantSeverity: finding.SeverityError,
		},
		{
			name:         "invalid timeout is a config error",
			files:        map[string]string{"a.go": "BAD\n"},
			params:       pass.ParamSet{ParamFormatters: []string{"gofumpt"}, ParamTimeout: 0},
			wantFiles:    []string{""},
			wantSeverity: finding.SeverityError,
		},
	}
}

func moduleCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "dotless module with grouped imports has no drift",
			files: map[string]string{
				"go.mod":     "module acme\n\ngo 1.25\n",
				"cmd/x/a.go": "package main\n",
			},
			params: pass.ParamSet{ParamFormatters: []string{"gofmt"}},
		},
		{
			name: "module found by walking up from a nested directory",
			files: map[string]string{
				"svc/go.mod":        "module acme\n",
				"svc/internal/a.go": "package x\n",
			},
			params: pass.ParamSet{ParamFormatters: []string{"gofmt"}},
		},
		{
			name:         "no go.mod at all drifts for the module-aware stub",
			files:        map[string]string{"a.go": "package x\n"},
			params:       pass.ParamSet{ParamFormatters: []string{"gofmt"}},
			wantFiles:    []string{"a.go"},
			wantSeverity: finding.SeverityError,
		},
	}
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range analyzeCases(t) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := newContext(testCase.files, testCase.params)
			got := NewAnalyzer().Analyze(ctx)
			if notRun := ctx.NotRun.Items(); !slices.Equal(notRun, testCase.wantRun) {
				t.Fatalf("NotRun = %v, want %v", notRun, testCase.wantRun)
			}
			if len(got) != len(testCase.wantFiles) {
				t.Fatalf("got %v, want files %v", got, testCase.wantFiles)
			}
			for idx, want := range testCase.wantFiles {
				if got[idx].File != want || got[idx].Severity != testCase.wantSeverity {
					t.Fatalf(
						"finding %d = %+v, want file %q severity %v",
						idx, got[idx], want, testCase.wantSeverity,
					)
				}
			}
			if testCase.wantMissing == "" {
				return
			}
			if _, err := os.Stat(testCase.wantMissing); err == nil {
				t.Fatalf("%s exists: the command ran", testCase.wantMissing)
			}
		})
	}
}

func TestRunAll_RecoversWorkerPanic(t *testing.T) {
	t.Parallel()

	jobs := []job{{path: "a.go", rel: "a.go", content: []byte("x"), dir: t.TempDir()}}
	got := runAll(jobs, [][]string{{}}, settings{concurrency: 1, timeout: time.Second})
	if len(got) != 1 || got[0].Severity != finding.SeverityInfo ||
		!strings.Contains(got[0].Message, "panic") {
		t.Fatalf("got %v, want one info finding naming the panic", got)
	}
}

func TestAnalyzer_RelativePathEntryIsSkipped(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(dir, "gofumpt"),
		[]byte("#!/bin/sh\n"),
		0o755,
	); err != nil {
		t.Fatalf("write planted binary: %v", err)
	}
	t.Chdir(dir)
	t.Setenv("PATH", ".")
	ctx := newContext(
		map[string]string{"a.go": "BAD\n"},
		pass.ParamSet{ParamFormatters: []string{"gofumpt"}},
	)
	got := NewAnalyzer().Analyze(ctx)
	want := []finding.Unavailable{{
		Analyzer: ID, Reason: "resolves to a relative path: gofumpt",
	}}
	if len(got) != 0 || !slices.Equal(ctx.NotRun.Items(), want) {
		t.Fatalf("got %v, not-run %v, want none and %v", got, ctx.NotRun.Items(), want)
	}
}

func TestAnalyzer_TempDirFailure(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	t.Setenv("TMPDIR", blocker)
	ctx := newContext(
		map[string]string{"a.go": "BAD\n"},
		pass.ParamSet{ParamFormatters: []string{"gofumpt"}},
	)
	got := NewAnalyzer().Analyze(ctx)
	if len(got) != 1 || !strings.Contains(got[0].Message, "make temp dir") {
		t.Fatalf("got %v, want one temp dir finding", got)
	}
}

func TestAnalyzer_AutoFormatterStatus(t *testing.T) {
	testCases := []struct {
		name  string
		files map[string]string
		want  []finding.Unavailable
	}{
		{
			name:  "biome config with a missing biome is reported",
			files: map[string]string{"a.ts": "x\n", "biome.json": "{}"},
			want:  []finding.Unavailable{{Analyzer: ID, Reason: "binary not found: biome"}},
		},
		{
			name:  "no biome config means no biome to miss",
			files: map[string]string{"a.ts": "x\n"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			ctx := newContext(testCase.files, pass.ParamSet{})
			if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
				t.Fatalf("findings = %v, want none", got)
			}
			if got := ctx.NotRun.Items(); !slices.Equal(got, testCase.want) {
				t.Errorf("NotRun = %v, want %v", got, testCase.want)
			}
		})
	}
}
