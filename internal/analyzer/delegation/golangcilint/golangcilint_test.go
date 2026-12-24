package golangcilint

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestRun_NoBinary(t *testing.T) {
	t.Parallel()

	findings := NewAnalyzer("", withoutVXC()).Analyze(&pass.Context{ProjectDir: "."})
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings with empty path, got %d", len(findings))
	}
}

func TestRun_MissingBinary(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer("/nonexistent/golangci-lint", withoutVXC())
	findings := analyzer.Analyze(&pass.Context{ProjectDir: "."})
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings for a missing binary, got %d: %+v", len(findings), findings)
	}
}

func TestRun_SilentTimeoutIsBusyNotAFailure(t *testing.T) {
	t.Parallel()

	script := writeExecSleepScriptNoGrandchild(t)
	analyzer := NewAnalyzer(script, withoutVXC())
	analyzer.timeout = 50 * time.Millisecond
	analyzer.pause = (&pauses{}).pause

	start := time.Now()
	findings := analyzer.Analyze(&pass.Context{ProjectDir: t.TempDir()})
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		t.Fatalf("Run took %v, want it killed near the 50ms timeout", elapsed)
	}
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for a timed-out run, got %d: %+v", len(findings), findings)
	}
	if findings[0].AnalyzerID != "golangci-lint" {
		t.Errorf("AnalyzerID = %q, want %q", findings[0].AnalyzerID, "golangci-lint")
	}
	if want := "golangci-lint was busy elsewhere"; !strings.HasPrefix(findings[0].Message, want) {
		t.Errorf("Message = %q, want prefix %q", findings[0].Message, want)
	}
	if findings[0].Severity != finding.SeverityWarning {
		t.Errorf("Severity = %v, want a warning", findings[0].Severity)
	}
}

func TestRun_BoundsOutput(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "noisy-golangci-lint")
	script := fmt.Sprintf("#!/bin/sh\nhead -c %d /dev/zero\n", command.MaxOutputBytes+1)
	writeStub(t, path, script)

	findings := NewAnalyzer(path, withoutVXC()).Analyze(&pass.Context{ProjectDir: t.TempDir()})
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(findings), findings)
	}
	want := fmt.Sprintf("golangci-lint failed: output exceeded %d bytes", command.MaxOutputBytes)
	if findings[0].Message != want {
		t.Errorf("Message = %q, want %q", findings[0].Message, want)
	}
}

func writeExecSleepScriptNoGrandchild(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "slow-golangci-lint")
	writeStub(t, path, "#!/bin/sh\nexec sleep 5\n")
	return path
}

func TestLintArgs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		target     string
		configFlag string
		wantConfig bool
	}{
		{
			name:   "no config discovered",
			target: "./...",
		},
		{
			name:       "config discovered",
			target:     "./...",
			configFlag: "/some/project/.golangci.yml",
			wantConfig: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			args := lintArgs(testCase.configFlag, testCase.target)

			if args[0] != "run" {
				t.Fatalf("args[0] = %q, want %q", args[0], "run")
			}
			if args[len(args)-1] != testCase.target {
				t.Errorf("last arg = %q, want target %q", args[len(args)-1], testCase.target)
			}
			for _, linter := range ForcedLinters() {
				if !containsPair(args, "-E", linter) {
					t.Errorf("args %v missing forced -E %s", args, linter)
				}
			}
			hasConfig := containsPair(args, "--config", testCase.configFlag)
			if hasConfig != testCase.wantConfig {
				t.Errorf(
					"--config %s present = %v, want %v",
					testCase.configFlag,
					hasConfig,
					testCase.wantConfig,
				)
			}
		})
	}
}

func containsPair(args []string, flag, value string) bool {
	for pos := 0; pos < len(args)-1; pos++ {
		if args[pos] == flag && args[pos+1] == value {
			return true
		}
	}
	return false
}

func TestRunLintSelectsWorkspaceModules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		selected []string
		modules  []string
	}{
		{name: "one selected module", selected: []string{"b"}, modules: []string{"b"}},
		{name: "no selection keeps all workspace modules", modules: []string{"a", "b", "c"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			work := "go 1.23\n\nuse (\n ./a\n ./b\n ./c\n)\n"
			if err := os.WriteFile(
				filepath.Join(root, "go.work"), []byte(work), 0o600,
			); err != nil {
				t.Fatal(err)
			}
			for _, module := range []string{"a", "b", "c"} {
				if err := os.Mkdir(filepath.Join(root, module), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			marker := filepath.Join(root, "targets")
			script := filepath.Join(root, "golangci-lint")
			body := fmt.Sprintf(
				"#!/bin/sh\ntarget=\nfor arg do target=$arg; done\n"+
					"printf '%%s\\n' \"$target\" >> '%s'\n"+
					"printf '{\"Issues\":[]}\\n'\n",
				marker,
			)
			writeStub(t, script, body)
			NewAnalyzer(script, withoutVXC()).runLint(
				&pass.Context{ProjectDir: root}, "", moduleTargets(root, testCase.selected),
			)
			output, err := os.ReadFile(marker)
			if err != nil {
				t.Fatalf("read targets: %v", err)
			}
			got := strings.Fields(string(output))
			want := make([]string, 0, len(testCase.modules))
			for _, module := range testCase.modules {
				want = append(want, filepath.Join(root, module)+"/...")
			}
			if !slices.Equal(got, want) {
				t.Errorf("lint targets = %v, want %v", got, want)
			}
		})
	}
}

func TestParseOutput_Raw(t *testing.T) {
	t.Parallel()

	out := `{"Issues": [{
  "FromLinter": "paralleltest", "Text": "missing the call to method parallel\n",
  "Severity": "warning", "Pos": {"Filename": "foo.go", "Line": 42}
}]}`
	findings := NewAnalyzer(
		"",
		withoutVXC(),
	).parseOutput(process.Result{Stdout: out}, nil, lintRoots{})
	want := []finding.Finding{
		delegated("paralleltest", "foo.go", 42, "missing the call to method parallel"),
	}
	if !slices.Equal(findings, want) {
		t.Fatalf("findings = %+v, want %+v", findings, want)
	}
}

func TestLintArgs_WaitsForTheLock(t *testing.T) {
	t.Parallel()

	args := lintArgs("", "./...")
	if !slices.Contains(args, "--allow-serial-runners") {
		t.Fatalf("args %v lack --allow-serial-runners", args)
	}
}

func TestLintArgs_ReportsEveryIssue(t *testing.T) {
	t.Parallel()

	args := lintArgs("", "./...")
	for _, flag := range []string{"--max-issues-per-linter=0", "--max-same-issues=0"} {
		if !slices.Contains(args, flag) {
			t.Errorf("args %v lack %s", args, flag)
		}
	}
}

func TestForcedLinters_LeavesNolintlintToNolintReason(t *testing.T) {
	t.Parallel()

	for _, linter := range ForcedLinters() {
		if linter == "nolintlint" {
			t.Errorf("ForcedLinters() = %v, want nolintlint left out", ForcedLinters())
		}
	}
	if containsPair(lintArgs("", "./..."), "-E", "nolintlint") {
		t.Errorf("lintArgs forces -E nolintlint, want it left out")
	}
}

func TestAnalyzer_runLint(t *testing.T) {
	t.Parallel()

	project := vxcWorkspace(t, "linters:\n  disable: [nilerr]\n")
	record := filepath.Join(t.TempDir(), "calls")
	analyzer := NewAnalyzer("", withoutVXC())
	analyzer.lint = vxcRunner{path: vxcStub(t, record, "1")}

	got := analyzer.runLint(
		&pass.Context{ProjectDir: project}, "", moduleTargets(project, nil),
	)

	original := filepath.Join(project, ".golangci.yml")
	want := []finding.Finding{
		analyzer.warning.At(
			original,
			0,
			"linters.disable turns off \"nilerr\", which this baseline "+
				"forces; an explicit disable wins over the forcing, so that check silently reports nothing",
			"drop \"nilerr\" from linters.disable, or accept the gap knowingly",
		),
		delegated("errcheck", "one/x.go", 2, "m"),
		delegated("errcheck", "two/x.go", 2, "m"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
	args := "lint -delegate=false -format json -max-issues-per-linter 0 -max-same-issues 0 " +
		"-config <copy> ./..."
	calls := recordedCalls(t, record)
	for index, module := range []string{"one", "two"} {
		wantCall := recordedCall{
			dir: filepath.Join(project, module), args: args, config: calls[0].config,
		}
		if calls[index] != wantCall {
			t.Errorf("call %d = %+v, want %+v", index, calls[index], wantCall)
		}
	}
	if filepath.Dir(calls[0].config) != project {
		t.Errorf("config copy %s, want it beside %s", calls[0].config, original)
	}
	assertNoCopy(t, project)
}

func TestAnalyzer_runLintRelativeRaisingConfig(t *testing.T) {
	t.Parallel()

	project := vxcWorkspace(t, "")
	config := filepath.Join(project, "build", "lint.yml")
	if err := os.MkdirAll(filepath.Dir(config), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("severity:\n  default: error\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(t.TempDir(), "calls")
	analyzer := NewAnalyzer("", withoutVXC())
	analyzer.lint = vxcRunner{path: vxcStub(t, record, "1")}

	got := analyzer.runLint(
		&pass.Context{ProjectDir: project}, "build/lint.yml",
		moduleTargets(project, []string{"one"}),
	)

	want := []finding.Finding{
		analyzer.warning.At(config, 0,
			"vxc ignores the config section(s) severity, so every finding it reports is a warning",
			"force golangci-lint with linter: golangci where those severities matter"),
		delegated("errcheck", "one/x.go", 2, "m"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
	if copyDir := filepath.Dir(
		recordedCalls(t, record)[0].config,
	); copyDir != filepath.Dir(
		config,
	) {
		t.Errorf("config copy in %s, want it beside %s", copyDir, config)
	}
	assertNoCopy(t, filepath.Dir(config))
}

func TestAnalyzer_runLintFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		config   string
		exitCode string
		want     string
	}{
		{
			name:     "vxc exits with a config error",
			config:   "linters:\n  enable: [errcheck]\n",
			exitCode: "3",
			want:     "vxc failed",
		},
		{
			name:     "the config cannot be copied",
			config:   "linters:\n  enable: errcheck\n",
			exitCode: "0",
			want:     "vxc config failed: enable is not a !!seq: " + errConfigShape.Error(),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			project := vxcWorkspace(t, testCase.config)
			analyzer := NewAnalyzer("", withoutVXC())
			record := filepath.Join(t.TempDir(), "calls")
			analyzer.lint = vxcRunner{path: vxcStub(t, record, testCase.exitCode)}

			got := analyzer.runLint(
				&pass.Context{ProjectDir: project}, "", moduleTargets(project, []string{"one"}),
			)

			want := []finding.Finding{analyzer.failure.New(testCase.want)}
			if !slices.Equal(got, want) {
				t.Fatalf("findings = %+v, want %+v", got, want)
			}
			assertNoCopy(t, project)
		})
	}
}

func TestAnalyzer_runLintChangedPackages(t *testing.T) {
	t.Parallel()

	project := vxcWorkspace(t, "")
	target := lintTarget{
		project: project, module: filepath.Join(project, "one"), packages: []string{"one"},
		changed: []string{"one"},
	}
	below := target
	if err := os.WriteFile(filepath.Join(project, "one", "x.go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	below.packages, below.changed = []string{"one/sub"}, []string{"one/sub"}
	testCases := []struct {
		name     string
		target   lintTarget
		exitCode string
		want     []finding.Finding
		wantGaps int
	}{
		{
			name: "a finding in the package", target: target, exitCode: "1",
			want: []finding.Finding{delegated("errcheck", "one/x.go", 2, "m")},
		},
		{name: "a finding outside the package is dropped", target: below, exitCode: "1"},
		{
			name: "build tags leave no file", target: target, exitCode: "5", wantGaps: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			analyzer := NewAnalyzer("", Selection{Extent: ExtentChangedPackages})
			record := filepath.Join(t.TempDir(), "calls")
			analyzer.lint = vxcRunner{path: vxcStub(t, record, testCase.exitCode)}
			ctx := &pass.Context{ProjectDir: project}

			got := analyzer.runLint(ctx, "", []lintTarget{testCase.target})

			if !slices.Equal(got, testCase.want) {
				t.Errorf("findings = %+v, want %+v", got, testCase.want)
			}
			if gaps := ctx.Gaps.Items(); len(gaps) != testCase.wantGaps {
				t.Errorf("Gaps = %v, want %d item(s)", gaps, testCase.wantGaps)
			}
		})
	}
}

func TestGolangciRunner_invocationNamesTheChangedPackages(t *testing.T) {
	t.Parallel()

	target := lintTarget{
		project: "/work", module: "/work/one", packages: []string{"one", "one/sub"},
	}

	got := golangciRunner{}.invocation(target, "")

	if want := lintArgs("", "./one", "./one/sub"); !slices.Equal(got.args, want) {
		t.Fatalf("args = %v, want %v", got.args, want)
	}
}

func assertNoCopy(t *testing.T, project string) {
	t.Helper()

	copies, err := filepath.Glob(filepath.Join(project, ".pulsarules-vxc-*"))
	if err != nil || len(copies) != 0 {
		t.Fatalf("config copies left behind: %v (err %v)", copies, err)
	}
}
