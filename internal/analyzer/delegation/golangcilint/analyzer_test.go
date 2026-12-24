package golangcilint

import (
	"cmp"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyzer_ReportsUnavailableWithoutBinary(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer("/nonexistent/golangci-lint", withoutVXC())
	ctx := &pass.Context{
		ProjectDir: t.TempDir(),
		Config:     &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{}},
	}
	if findings := analyzer.Analyze(ctx); len(findings) != 0 {
		t.Fatalf("got %d findings, want 0: %+v", len(findings), findings)
	}
	want := []finding.Unavailable{{Analyzer: ID, Reason: "binary not found"}}
	if got := ctx.NotRun.Items(); !slices.Equal(got, want) {
		t.Fatalf("NotRun = %v, want %v", got, want)
	}
}

func TestAnalyzer_EmptyPathIsNotUnavailable(t *testing.T) {
	t.Parallel()

	ctx := &pass.Context{ProjectDir: t.TempDir()}
	if got := NewAnalyzer(
		"",
		withoutVXC(),
	).Analyze(ctx); len(got) != 0 ||
		len(ctx.NotRun.Items()) != 0 {
		t.Fatalf("empty path: findings %v, not-run %v, want none", got, ctx.NotRun.Items())
	}
}

func TestAnalyzer_AnalyzeParityOnRealBinaries(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs vxc and golangci-lint on a fixture workspace")
	}
	vxc, err := exec.LookPath(cmp.Or(strings.TrimSpace(os.Getenv("PULSARULES_VXC")), "vxc"))
	if err != nil {
		t.Skipf("vxc not found (set PULSARULES_VXC to its path): %v", err)
	}
	golangci, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skipf("golangci-lint not found on PATH: %v", err)
	}

	testCases := []struct {
		name   string
		runner Runner
	}{
		{name: "golangci-lint", runner: RunnerGolangci},
		{name: "vxc", runner: RunnerVXC},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			project := t.TempDir()
			if copyErr := os.CopyFS(
				project,
				os.DirFS(filepath.Join("testdata", "vxcparity")),
			); copyErr != nil {
				t.Fatal(copyErr)
			}
			analyzer := NewAnalyzer(golangci, Selection{Runner: testCase.runner, VXCPath: vxc})
			ctx := &pass.Context{ProjectDir: project}

			got := analyzer.Analyze(ctx)

			if !slices.Equal(got, parityFindings()) {
				t.Fatalf("findings = %+v, want %+v", got, parityFindings())
			}
			assertNoCopy(t, project)
		})
	}
}

func TestAnalyzer_Command(t *testing.T) {
	t.Parallel()
	tools := t.TempDir()
	vxc, golangci := filepath.Join(tools, "vxc"), filepath.Join(tools, "golangci-lint")
	writeStub(t, vxc, "#!/bin/sh\n")
	writeStub(t, golangci, "#!/bin/sh\n")
	const missing = "/nonexistent/linter"
	testCases := []struct {
		name      string
		selection Selection
		golangci  string
		params    map[string]any
		want      []string
		wantErr   error
	}{
		{
			name:      "vxc is preferred",
			selection: Selection{VXCPath: vxc},
			golangci:  golangci,
			want:      []string{vxc, "lint", "-delegate=false", "./..."},
		},
		{
			name:      "golangci-lint is the reserve without vxc",
			selection: withoutVXC(),
			golangci:  golangci,
			want:      []string{golangci, "run", "--allow-parallel-runners", "./..."},
		},
		{
			name:      "the configured file reaches the chosen linter",
			selection: withoutVXC(),
			golangci:  golangci,
			params:    map[string]any{ParamConfigPath: "/etc/lint.yml"},
			want: []string{
				golangci, "run", "--allow-parallel-runners", "--config", "/etc/lint.yml", "./...",
			},
		},
		{
			name:      "neither linter is installed",
			selection: withoutVXC(),
			golangci:  missing,
			wantErr:   errNoLinter,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewAnalyzer(testCase.golangci, testCase.selection).
				Command(t.TempDir(), testCase.params)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("command = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestNewErrors_DropsWhatTheLinterReported(t *testing.T) {
	t.Parallel()

	linted := []finding.Finding{
		{AnalyzerID: "vet", File: "a.go", Line: 3, IsBuildError: true},
		{AnalyzerID: "errcheck", File: "b.go", Line: 5},
	}
	same := finding.Finding{AnalyzerID: "build", File: "a.go", Line: 3}
	other := finding.Finding{AnalyzerID: "build", File: "b.go", Line: 5}

	got := newErrors(linted, []finding.Finding{same, other})

	if !slices.Equal(got, []finding.Finding{other}) {
		t.Fatalf("newErrors() = %+v, want only %+v", got, other)
	}
}

func TestAnalyzer_KeepsTheUserTagsBesideItsOwn(t *testing.T) {
	project := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module acme.test\n\ngo 1.24\n",
		"goenv":        "GOFLAGS=-tags=acme\n",
		"size.go":      "//go:build acme\n\npackage acme\n\nconst size = 1\n",
		"size_test.go": "//go:build integration\n\npackage acme\n\nvar _ = size\n",
	} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOENV", filepath.Join(project, "goenv"))
	t.Setenv("GOFLAGS", "")
	ctx := &pass.Context{
		ProjectDir:   project,
		ChangedFiles: []pass.FileChange{{Path: "size.go", Extension: ".go"}},
		Workspace:    source.NewProvider(project, source.SkipSet{}),
	}
	analyzer := NewAnalyzer("", Selection{
		Extent: ExtentChangedPackages, VXCPath: "/nonexistent/vxc", Runner: RunnerGolangci,
	})

	for _, hit := range analyzer.Analyze(ctx) {
		if hit.IsBuildError {
			t.Errorf("finding = %+v, want the integration build to keep the acme tag", hit)
		}
	}
}
