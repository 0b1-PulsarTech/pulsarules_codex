package golangcilint

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type selectedRunner struct {
	name     string
	binary   string
	isNotRun bool
	isForced bool
}

func TestParseRunner(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		raw       string
		want      Runner
		wantKnown bool
	}{
		{name: "empty is auto", raw: "", want: RunnerAuto, wantKnown: true},
		{name: "auto", raw: "auto", want: RunnerAuto, wantKnown: true},
		{name: "vxc with spaces and caps", raw: " VXC ", want: RunnerVXC, wantKnown: true},
		{name: "golangci", raw: "golangci", want: RunnerGolangci, wantKnown: true},
		{name: "the tool name is not a value", raw: "golangci-lint", want: RunnerAuto},
		{name: "unknown", raw: "other", want: RunnerAuto},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, known := ParseRunner(testCase.raw)
			if got != testCase.want || known != testCase.wantKnown {
				t.Fatalf("ParseRunner(%q) = %q, %v", testCase.raw, got, known)
			}
		})
	}
}

func TestAnalyzer_selectRunner(t *testing.T) {
	t.Parallel()

	vxc, golangci, absent := runnerBinaries(t)
	runSelectCases(t, []selectCase{
		{
			name:      "auto prefers vxc",
			selection: Selection{VXCPath: vxc},
			golangci:  golangci,
			want:      selectedRunner{name: "vxc", binary: vxc},
		},
		{
			name:      "auto falls back to golangci-lint",
			selection: Selection{VXCPath: absent},
			golangci:  golangci,
			want:      selectedRunner{name: "golangci-lint", binary: golangci},
		},
		{
			name:      "auto with neither binary is not run",
			selection: Selection{VXCPath: absent},
			golangci:  absent,
			want:      selectedRunner{isNotRun: true},
		},
		{
			name:      "auto with no golangci-lint configured runs nothing",
			selection: Selection{VXCPath: absent},
			want:      selectedRunner{},
		},
		{
			name:       "config forces golangci over a present vxc",
			selection:  Selection{VXCPath: vxc},
			configured: RunnerGolangci,
			golangci:   golangci,
			want:       selectedRunner{name: "golangci-lint", binary: golangci},
		},
		{
			name:       "config forces vxc and vxc is missing",
			selection:  Selection{VXCPath: absent},
			configured: RunnerVXC,
			golangci:   golangci,
			want:       selectedRunner{isForced: true},
		},
		{
			name:       "env forces golangci over the config",
			selection:  Selection{Runner: RunnerGolangci, VXCPath: vxc},
			configured: RunnerVXC,
			golangci:   golangci,
			want:       selectedRunner{name: "golangci-lint", binary: golangci},
		},
		{
			name:       "env forces vxc over the config",
			selection:  Selection{Runner: RunnerVXC, VXCPath: vxc},
			configured: RunnerGolangci,
			golangci:   golangci,
			want:       selectedRunner{name: "vxc", binary: vxc},
		},
		{
			name:      "env forces golangci and golangci-lint is missing",
			selection: Selection{Runner: RunnerGolangci, VXCPath: vxc},
			golangci:  absent,
			want:      selectedRunner{isForced: true},
		},
		{
			name:      "env forces vxc and neither binary exists",
			selection: Selection{Runner: RunnerVXC, VXCPath: absent},
			want:      selectedRunner{isForced: true},
		},
	})
}

func TestAnalyzer_selectRunnerConfigSeverity(t *testing.T) {
	t.Parallel()

	vxc, golangci, absent := runnerBinaries(t)
	raising := writeConfig(t, ".golangci.yml", "severity:\n  rules:\n    - severity: error\n")
	quiet := writeConfig(t, ".golangci.yml", "severity:\n  default: warning\n")
	inTOML := writeConfig(t, ".golangci.toml", "version = \"2\"\n")
	runSelectCases(t, []selectCase{
		{
			name:       "auto keeps golangci-lint when the config raises a severity",
			selection:  Selection{VXCPath: vxc},
			configFlag: raising,
			golangci:   golangci,
			want:       selectedRunner{name: "golangci-lint", binary: golangci},
		},
		{
			name:       "auto runs vxc on a raising config when golangci-lint is missing",
			selection:  Selection{VXCPath: vxc},
			configFlag: raising,
			golangci:   absent,
			want:       selectedRunner{name: "vxc", binary: vxc},
		},
		{
			name:       "auto runs vxc when the severity section changes nothing",
			selection:  Selection{VXCPath: vxc},
			configFlag: quiet,
			golangci:   golangci,
			want:       selectedRunner{name: "vxc", binary: vxc},
		},
		{
			name:       "auto keeps golangci-lint on a toml config",
			selection:  Selection{VXCPath: vxc},
			configFlag: inTOML,
			golangci:   golangci,
			want:       selectedRunner{name: "golangci-lint", binary: golangci},
		},
		{
			name:       "forced vxc runs on a raising config",
			selection:  Selection{Runner: RunnerVXC, VXCPath: vxc},
			configFlag: raising,
			golangci:   golangci,
			want:       selectedRunner{name: "vxc", binary: vxc},
		},
	})
}

type selectCase struct {
	name       string
	selection  Selection
	configured Runner
	configFlag string
	golangci   string
	want       selectedRunner
}

func runnerBinaries(t *testing.T) (vxc, golangci, absent string) {
	t.Helper()

	binDir := t.TempDir()
	vxc = filepath.Join(binDir, "vxc")
	golangci = filepath.Join(binDir, "golangci-lint")
	writeStub(t, vxc, "#!/bin/sh\nexit 0\n")
	writeStub(t, golangci, "#!/bin/sh\nexit 0\n")
	return vxc, golangci, filepath.Join(binDir, "absent")
}

func runSelectCases(t *testing.T, testCases []selectCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			lint, err := NewAnalyzer(testCase.golangci, testCase.selection).
				selectRunner(testCase.configured, testCase.configFlag)
			got := selectedRunner{
				isNotRun: errors.Is(err, errNoLinter),
				isForced: err != nil && !errors.Is(err, errNoLinter),
			}
			if lint != nil {
				got.name, got.binary = lint.name(), lint.binary()
			}
			if got != testCase.want {
				t.Fatalf("selected %+v (err %v), want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestAnalyzer_AnalyzeForcedRunnerMissing(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		selection Selection
		params    map[string]any
		want      string
	}{
		{
			name:      "vxc forced by config",
			selection: withoutVXC(),
			params:    map[string]any{ParamLinter: "vxc"},
			want: "linter vxc is forced (config linter: or PULSARULES_LINTER) " +
				"but its binary \"/nonexistent/vxc\" was not found",
		},
		{
			name:      "golangci forced by env",
			selection: Selection{Runner: RunnerGolangci, VXCPath: "/nonexistent/vxc"},
			want: "linter golangci is forced (config linter: or PULSARULES_LINTER) " +
				"but its binary \"/nonexistent/golangci-lint\" was not found",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{
				ProjectDir: t.TempDir(),
				Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
					ID: {Params: testCase.params},
				}},
			}
			got := NewAnalyzer("/nonexistent/golangci-lint", testCase.selection).Analyze(ctx)
			want := []finding.Finding{{
				AnalyzerID: ID,
				Severity:   finding.SeverityError,
				Category:   finding.CatSyntax,
				Message:    testCase.want,
			}}
			if !slices.Equal(got, want) {
				t.Fatalf("findings = %+v, want %+v", got, want)
			}
			if items := ctx.NotRun.Items(); len(items) != 0 {
				t.Fatalf("not run = %v, want none: a forced runner fails, it is not skipped", items)
			}
		})
	}
}

func TestAnalyzer_selectRunnerFindsVXCOutsidePath(t *testing.T) {
	vxc, _, _ := runnerBinaries(t)
	binDir := filepath.Dir(vxc)
	home := t.TempDir()
	homeVXC := filepath.Join(home, "go", "bin", "vxc")
	if err := os.MkdirAll(filepath.Dir(homeVXC), 0o700); err != nil {
		t.Fatal(err)
	}
	writeStub(t, homeVXC, "#!/bin/sh\nexit 0\n")
	gopath := t.TempDir()
	gopathVXC := filepath.Join(gopath, "bin", "vxc")
	if err := os.MkdirAll(filepath.Dir(gopathVXC), 0o700); err != nil {
		t.Fatal(err)
	}
	writeStub(t, gopathVXC, "#!/bin/sh\nexit 0\n")
	testCases := []struct {
		name   string
		gobin  string
		gopath string
		home   string
		extent Extent
		want   selectedRunner
	}{
		{
			name: "GOBIN", gobin: binDir, gopath: gopath, home: home,
			extent: ExtentChangedPackages,
			want:   selectedRunner{name: "vxc", binary: vxc},
		},
		{
			name: "GOPATH bin", gopath: gopath, home: home, extent: ExtentChangedPackages,
			want: selectedRunner{name: "vxc", binary: gopathVXC},
		},
		{
			name: "the default GOPATH in the home directory", home: home,
			extent: ExtentChangedPackages,
			want:   selectedRunner{name: "vxc", binary: homeVXC},
		},
		{
			name: "nowhere", home: t.TempDir(), extent: ExtentChangedPackages,
			want: selectedRunner{isNotRun: true},
		},
		{
			name: "the full run reads PATH alone", gobin: binDir, home: home,
			want: selectedRunner{isNotRun: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			t.Setenv("GOBIN", testCase.gobin)
			t.Setenv("GOPATH", testCase.gopath)
			t.Setenv("HOME", testCase.home)

			lint, err := NewAnalyzer("golangci-lint", Selection{
				Extent: testCase.extent,
			}).selectRunner(RunnerAuto, "")

			got := selectedRunner{isNotRun: errors.Is(err, errNoLinter)}
			if lint != nil {
				got.name, got.binary = lint.name(), lint.binary()
			}
			if got != testCase.want {
				t.Fatalf("selected %+v (err %v), want %+v", got, err, testCase.want)
			}
		})
	}
}

func writeConfig(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestAnalyzer_selectRunnerRefusesAMissingVXCPath(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "vxc")
	lint, err := NewAnalyzer("go", Selection{
		VXCPath: missing, Extent: ExtentChangedPackages,
	}).selectRunner(RunnerAuto, "")

	if lint != nil || err == nil || errors.Is(err, errNoLinter) {
		t.Fatalf("selectRunner() = %v, %v, want the missing path named", lint, err)
	}
}
