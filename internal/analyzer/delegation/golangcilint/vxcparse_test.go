package golangcilint

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func delegated(linter, file string, line int, message string) finding.Finding {
	return finding.Finding{
		AnalyzerID: "golangci-lint/" + linter,
		Tool:       "golangci-lint",
		Severity:   finding.SeverityWarning,
		Category:   finding.CatSyntax,
		File:       file,
		Line:       line,
		Message:    message,
	}
}

func parityFindings() []finding.Finding {
	return []finding.Finding{
		delegated(
			"errcheck",
			"alpha/alpha.go",
			6,
			"Error return value of `os.Remove` is not checked",
		),
		delegated("unused", "alpha/alpha.go", 9, "func unusedHelper is unused"),
		delegated("forcetypeassert", "beta/beta.go", 12, "type assertion must be checked"),
		delegated("nilerr", "beta/beta.go", 18, "error is not nil (line 16) but it returns nil"),
	}
}

func vxcAnalyzer() *Analyzer {
	analyzer := NewAnalyzer("", withoutVXC())
	analyzer.lint = vxcRunner{path: "vxc"}
	return analyzer
}

func TestParseVXCIssues(t *testing.T) {
	t.Parallel()

	row := `{"file":"a.go","line":3,"rule":"errcheck","severity":"error","message":"m"}`
	want := []lintIssue{
		{FromLinter: "errcheck", Text: "m", Pos: lintPos{Filename: "a.go", Line: 3}},
	}
	testCases := []struct {
		name    string
		stdout  string
		want    []lintIssue
		wantErr error
	}{
		{name: "empty array", stdout: "[]\n", want: []lintIssue{}},
		{name: "one row drops the constant severity", stdout: "[" + row + "]", want: want},
		{
			name:   "log line before the array",
			stdout: "level=info msg=\"go [x]\"\n[" + row + "]",
			want:   want,
		},
		{
			name:   "nolint-unused rows are dropped",
			stdout: `[{"file":"b.go","line":1,"rule":"nolint-unused","message":"x"},` + row + "]",
			want:   want,
		},
		{name: "empty stdout", stdout: "", wantErr: errNoArray},
		{name: "null", stdout: "null\n", wantErr: errNoArray},
		{name: "truncated array", stdout: "[" + row, wantErr: errVXCDecode},
		{name: "log line opening with a bracket", stdout: "[warn] slow\n[]", wantErr: errVXCDecode},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseVXCIssues([]byte(testCase.stdout))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("issues = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestVXCRunner_parseOutput(t *testing.T) {
	t.Parallel()

	analyzer := vxcAnalyzer()
	row := `[{"file":"a.go","line":3,"rule":"errcheck","severity":"error","message":"m"}]`
	testCases := []struct {
		name   string
		result process.Result
		cmdErr error
		want   []finding.Finding
	}{
		{name: "exit 0 with no findings", result: process.Result{Stdout: "[]\n"}},
		{
			name:   "exit 1 with findings",
			result: process.Result{Stdout: row},
			cmdErr: failedExit("1"),
			want:   []finding.Finding{delegated("errcheck", "a.go", 3, "m")},
		},
		{
			name:   "exit 7 is a typecheck failure, not a clean run",
			result: process.Result{Stdout: "[]", Stderr: "typechecking error: pattern"},
			cmdErr: failedExit("7"),
			want: []finding.Finding{
				analyzer.failure.New("vxc failed: typechecking error: pattern"),
			},
		},
		{
			name:   "exit 5 on a module without go files",
			result: process.Result{Stderr: "no go files to analyze"},
			cmdErr: failedExit("5"),
			want:   []finding.Finding{analyzer.failure.New("vxc failed: no go files to analyze")},
		},
		{
			name:   "a silent timeout is a failure, not a busy lock",
			cmdErr: timedOutError(),
			want:   []finding.Finding{analyzer.failure.New("vxc failed")},
		},
		{
			name: "exit 0 with empty stdout",
			want: []finding.Finding{analyzer.failure.New(
				"failed to parse vxc output: " + errNoArray.Error(),
			)},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			roots := lintRoots{project: "/work", bases: []string{"/work"}}
			got := analyzer.parseOutput(testCase.result, testCase.cmdErr, roots)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestVXCRunner_decodeMatchesGolangciOnRealOutput(t *testing.T) {
	t.Parallel()

	golden := filepath.Join("testdata", "vxcgolden")
	project := "/work/project"
	vxcFindings := make([]finding.Finding, 0, len(parityFindings()))
	golangciFindings := make([]finding.Finding, 0, len(parityFindings()))
	for _, module := range []string{"alpha", "beta"} {
		vxcOut := readGolden(t, filepath.Join(golden, "vxc_"+module+".json"))
		call := vxcRunner{}.invocation(
			lintTarget{project: project, module: filepath.Join(project, module)}, "",
		)
		vxcFindings = append(vxcFindings, vxcAnalyzer().parseOutput(
			process.Result{Stdout: vxcOut}, failedExit("1"), call.roots,
		)...)
		golangciOut := readGolden(t, filepath.Join(golden, "golangci_"+module+".json"))
		golangciFindings = append(golangciFindings, NewAnalyzer("", withoutVXC()).parseOutput(
			process.Result{Stdout: golangciOut}, failedExit("1"), newLintRoots(
				lintTarget{project: project, module: project}, "",
			),
		)...)
	}
	if !slices.Equal(vxcFindings, parityFindings()) {
		t.Fatalf("vxc findings = %+v, want %+v", vxcFindings, parityFindings())
	}
	if !slices.Equal(golangciFindings, vxcFindings) {
		t.Fatalf("golangci findings = %+v, vxc findings = %+v", golangciFindings, vxcFindings)
	}
}

func readGolden(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestDisabledVXCLinters(t *testing.T) {
	t.Parallel()

	for _, disabled := range disabledVXCLinters() {
		if strings.TrimSpace(disabled.reason) == "" {
			t.Errorf("disabled vxc linter %q has no reason", disabled.name)
		}
	}
	if !isDisabledVXCLinter("nolint-unused") {
		t.Errorf("nolint-unused is enabled for vxc: %+v", disabledVXCLinters())
	}
	if isDisabledVXCLinter("errcheck") {
		t.Fatalf("errcheck is disabled for vxc: %+v", disabledVXCLinters())
	}
}

func TestVXCRunner_invocation(t *testing.T) {
	t.Parallel()

	got := vxcRunner{path: "vxc"}.invocation(
		lintTarget{project: "/work", module: "/work/alpha"}, "/work/.pulsarules-vxc-1.yml",
	)
	if got.dir != "/work/alpha" {
		t.Fatalf("dir = %q, want the module", got.dir)
	}
	if file, _ := got.roots.place("acme.go"); file != "alpha/acme.go" {
		t.Fatalf("place() = %q, want it under the module", file)
	}
	wantArgs := []string{
		"lint", "-delegate=false", "-format", "json",
		"-max-issues-per-linter", "0", "-max-same-issues", "0",
		"-config", "/work/.pulsarules-vxc-1.yml", "./...",
	}
	if !slices.Equal(got.args, wantArgs) {
		t.Fatalf("args = %v, want %v", got.args, wantArgs)
	}
}

func TestVXCRunner_batches(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		packages []string
		want     []string
	}{
		{
			name:     "one call per package",
			packages: []string{"one", "two"},
			want:     []string{"one", "two"},
		},
		{
			name:     "a package below a listed one is covered by it",
			packages: []string{"one", "one-more", "one/sub"}, want: []string{"one", "one-more"},
		},
		{name: "a whole module is one call"},
		{
			name:     "many packages cost less as one module",
			packages: []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9"},
		},
		{name: "the root covers all", packages: []string{".", "one"}, want: []string{"."}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			batches := vxcRunner{}.batches(testCase.packages)
			if len(batches) == 0 {
				t.Fatal("batches() is empty, so nothing would be linted")
			}
			got := slices.Concat(batches...)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("batches() = %v, want %v", got, testCase.want)
			}
		})
	}
}
