package golangcilint

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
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
			if err := os.CopyFS(
				project,
				os.DirFS(filepath.Join("testdata", "vxcparity")),
			); err != nil {
				t.Fatal(err)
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
