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

			args := lintArgs(testCase.target, testCase.configFlag)

			if args[0] != "run" {
				t.Fatalf("args[0] = %q, want %q", args[0], "run")
			}
			if args[len(args)-1] != testCase.target {
				t.Errorf("last arg = %q, want target %q", args[len(args)-1], testCase.target)
			}
			for _, linter := range forcedLinters() {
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

func TestParseGoWorkModules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		write   bool
		want    []string
	}{
		{
			name:    "single lines",
			content: "go 1.22.0\n\nuse ./internal/foo\n\nuse ./cmd/bar\n\nreplace example.com/old => ../local/new\n",
			write:   true,
			want:    []string{"./internal/foo", "./cmd/bar"},
		},
		{
			name:    "block",
			content: "go 1.22.0\n\nuse (\n\t./a // first\n\t\"./b\"\n)\n",
			write:   true,
			want:    []string{"./a", "./b"},
		},
		{name: "missing file"},
		{name: "malformed falls back to nil", content: "bogus directive\n", write: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if testCase.write {
				path := filepath.Join(dir, "go.work")
				if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := parseGoWorkModules(dir); !slices.Equal(got, testCase.want) {
				t.Fatalf("parseGoWorkModules() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestSelectedLintModules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		selected []string
		want     []string
	}{
		{
			name:     "selection retains matching workspace modules",
			selected: []string{"b", "c"}, want: []string{"./b", "./c"},
		},
		{name: "empty selection keeps all modules", want: []string{"./a", "./b", "./c"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := []string{"./a", "./b", "./c"}
			got = selectedLintModules(got, testCase.selected)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("selectedLintModules = %v, want %v", got, testCase.want)
			}
		})
	}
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
			NewAnalyzer(script, withoutVXC()).runLint(root, "", testCase.selected)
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

func TestResolvedConfigFlag_Explicit(t *testing.T) {
	t.Parallel()

	result := resolvedConfigFlag("/some/project", "/explicit/path/.golangci.yml")
	if result != "/explicit/path/.golangci.yml" {
		t.Errorf("expected explicit path, got %q", result)
	}
}

func TestResolvedConfigFlag_AutoDiscovery(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(dir, ".golangci.yml"),
		[]byte("linters:\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	result := resolvedConfigFlag(dir, "")
	if result != filepath.Join(dir, ".golangci.yml") {
		t.Errorf("expected %q, got %q", filepath.Join(dir, ".golangci.yml"), result)
	}
}

func TestResolvedConfigFlag_ToolsDirectory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	toolsDir := filepath.Join(dir, "tools")
	if err := os.MkdirAll(toolsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(toolsDir, ".golangci.yml"),
		[]byte("linters:\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	result := resolvedConfigFlag(dir, "")
	if result != filepath.Join(toolsDir, ".golangci.yml") {
		t.Errorf("expected %q, got %q", filepath.Join(toolsDir, ".golangci.yml"), result)
	}
}

func TestResolvedConfigFlag_NotFound(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	result := resolvedConfigFlag(dir, "")
	if result != "" {
		t.Errorf("expected empty when no config found, got %q", result)
	}
}

func TestParseOutput_Raw(t *testing.T) {
	t.Parallel()

	out := `{"Issues": [{
  "FromLinter": "errcheck", "Text": "unchecked error", "Severity": "warning",
  "Pos": {"Filename": "foo.go", "Line": 42}
}]}`
	findings := NewAnalyzer(
		"",
		withoutVXC(),
	).parseOutput(process.Result{Stdout: out}, nil, lintRoots{})
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}
	if findings[0].AnalyzerID != "golangci-lint/errcheck" {
		t.Errorf("AnalyzerID = %q", findings[0].AnalyzerID)
	}
	if findings[0].File != "foo.go" {
		t.Errorf("File = %q", findings[0].File)
	}
	if findings[0].Line != 42 {
		t.Errorf("Line = %d", findings[0].Line)
	}
}

func TestLintArgs_WaitsForTheLock(t *testing.T) {
	t.Parallel()

	args := lintArgs("./...", "")
	if !slices.Contains(args, "--allow-serial-runners") {
		t.Fatalf("args %v lack --allow-serial-runners", args)
	}
}

func TestLintArgs_ReportsEveryIssue(t *testing.T) {
	t.Parallel()

	args := lintArgs("./...", "")
	for _, flag := range []string{"--max-issues-per-linter=0", "--max-same-issues=0"} {
		if !slices.Contains(args, flag) {
			t.Errorf("args %v lack %s", args, flag)
		}
	}
}

func TestForcedLinters_LeavesNolintlintToNolintReason(t *testing.T) {
	t.Parallel()

	for _, linter := range forcedLinters() {
		if linter == "nolintlint" {
			t.Errorf("forcedLinters() = %v, want nolintlint left out", forcedLinters())
		}
	}
	if containsPair(lintArgs("./...", ""), "-E", "nolintlint") {
		t.Errorf("lintArgs forces -E nolintlint, want it left out")
	}
}

type recordedCall struct {
	dir    string
	args   string
	config string
}

func vxcWorkspace(t *testing.T, config string) string {
	t.Helper()

	project := t.TempDir()
	for _, module := range []string{"one", "two"} {
		if err := os.MkdirAll(filepath.Join(project, module), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"go.work":       "go 1.27\n\nuse (\n ./one\n ./two\n)\n",
		".golangci.yml": config,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(project, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func vxcStub(t *testing.T, record string, exitCode string) string {
	t.Helper()

	stub := filepath.Join(t.TempDir(), "vxc")
	writeStub(t, stub, "#!/bin/sh\n"+
		"printf '%s|%s\\n' \"$(pwd)\" \"$*\" >> '"+record+"'\n"+
		"printf '[{\"file\":\"x.go\",\"line\":2,\"rule\":\"errcheck\",\"message\":\"m\"}]\\n'\n"+
		"exit "+exitCode+"\n")
	return stub
}

func recordedCalls(t *testing.T, record string) []recordedCall {
	t.Helper()

	content, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	var calls []recordedCall
	for line := range strings.Lines(strings.TrimSpace(string(content))) {
		dir, args, _ := strings.Cut(strings.TrimSpace(line), "|")
		fields := strings.Fields(args)
		config := fields[len(fields)-2]
		fields[len(fields)-2] = "<copy>"
		calls = append(
			calls,
			recordedCall{dir: dir, args: strings.Join(fields, " "), config: config},
		)
	}
	return calls
}

func TestAnalyzer_runLint(t *testing.T) {
	t.Parallel()

	project := vxcWorkspace(t, "linters:\n  disable: [nilerr]\n")
	record := filepath.Join(t.TempDir(), "calls")
	analyzer := NewAnalyzer("", withoutVXC())
	analyzer.lint = vxcRunner{path: vxcStub(t, record, "1")}

	got := analyzer.runLint(project, "", nil)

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

			got := analyzer.runLint(project, "", []string{"one"})

			want := []finding.Finding{analyzer.failure.New(testCase.want)}
			if !slices.Equal(got, want) {
				t.Fatalf("findings = %+v, want %+v", got, want)
			}
			assertNoCopy(t, project)
		})
	}
}

func assertNoCopy(t *testing.T, project string) {
	t.Helper()

	copies, err := filepath.Glob(filepath.Join(project, ".pulsarules-vxc-*"))
	if err != nil || len(copies) != 0 {
		t.Fatalf("config copies left behind: %v (err %v)", copies, err)
	}
}
