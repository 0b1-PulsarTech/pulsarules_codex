package examplecompile

import (
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

type fakeTools struct {
	missing map[string]bool
	stdout  map[string]string
	exit    map[string]int
	calls   []process.Command
	notRun  []string

	stdoutDir map[string]string
}

func (fake *fakeTools) look(name string) (string, error) {
	if fake.missing[name] {
		return "", errors.New("not found")
	}
	return "/opt/acme/bin/" + name, nil
}

func (fake *fakeTools) run(cmd process.Command) (process.Result, error) {
	fake.calls = append(fake.calls, cmd)
	stdout := cmp.Or(fake.stdoutDir[filepath.Base(cmd.Dir)], fake.stdout[cmd.Name])
	result := process.Result{Stdout: stdout}
	if code := fake.exit[cmd.Name]; code != 0 {
		return result, &exec.ExitError{ProcessState: exitState(code)}
	}
	return result, nil
}

func (fake *fakeTools) options(scratch string) Options {
	return Options{
		Scratch: scratch, Look: fake.look, Run: fake.run,
		NotRun: func(line string) { fake.notRun = append(fake.notRun, line) },
	}
}

func exitState(code int) *os.ProcessState {
	cmd := exec.CommandContext(context.Background(), "sh", "-c", "exit "+strconv.Itoa(code))
	_ = cmd.Run()
	return cmd.ProcessState
}

func tsExample(text string) Example {
	return Example{Lang: TypeScript, Text: text, Locate: at}
}

func TestRunReportsMappedDiagnostics(t *testing.T) {
	t.Parallel()

	fake := &fakeTools{
		stdout: map[string]string{
			"tsgo": "ex_0002.ts(2,7): error TS2322: Type 'string' is not assignable to type 'number'.\n",
		},
		exit:    map[string]int{"tsgo": 2},
		missing: map[string]bool{"ruff": true, "dart": true},
	}
	examples := []Example{
		tsExample("const a = 1;"),
		tsExample("const a = 1;\nconst b: number = 's';"),
	}
	got := Run(fake.options(t.TempDir()), examples)
	want := []string{
		"doc.md:2: typescript example: ts2322 Type 'string' is not assignable to type 'number'.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
	if len(fake.calls) != 1 || fake.calls[0].Name != "tsgo" {
		t.Errorf("calls = %+v, want one tsgo call", fake.calls)
	}
}

func TestRunSkipsAbsentTool(t *testing.T) {
	t.Parallel()

	fake := &fakeTools{missing: map[string]bool{"tsgo": true}}
	got := Run(fake.options(t.TempDir()), []Example{tsExample("const a = 1;")})
	if len(got) != 0 || len(fake.calls) != 0 {
		t.Fatalf("problems = %q, calls = %d, want none", got, len(fake.calls))
	}
	if len(fake.notRun) != 1 || !strings.Contains(fake.notRun[0], "tsgo") {
		t.Errorf("not-run lines = %q, want one naming tsgo", fake.notRun)
	}
}

func TestRunWritesOneFilePerExample(t *testing.T) {
	t.Parallel()

	fake := &fakeTools{}
	scratch := t.TempDir()
	Run(fake.options(scratch), []Example{tsExample("const a = 1;"), tsExample("const b = 2;")})
	files, err := filepath.Glob(filepath.Join(scratch, "*", "ex_*.ts"))
	if err != nil || len(files) != 2 {
		t.Errorf("files = %v, %v, want 2 example files", files, err)
	}
}

func TestRunFailsWhenToolCrashes(t *testing.T) {
	t.Parallel()

	fake := &fakeTools{exit: map[string]int{"tsgo": 9}}
	got := Run(fake.options(t.TempDir()), []Example{tsExample("const a = 1;")})
	if len(got) != 1 || !strings.Contains(got[0], "tsgo") {
		t.Errorf("problems = %q, want one naming tsgo", got)
	}
}

func TestRunIgnoresNamesAssumedFromContext(t *testing.T) {
	t.Parallel()

	fake := &fakeTools{
		stdout: map[string]string{
			"tsgo": "ex_0001.ts(1,1): error TS2304: Cannot find name 'repo'.\n" +
				"ex_0001.ts(2,1): error TS2307: Cannot find module './x'.\n",
			"ruff": `[{"code":"F821","filename":"ex_0001.py","message":"Undefined name x",` +
				`"location":{"row":1}}]`,
			"dart": `{"version":1,"diagnostics":[{"code":"undefined_identifier",` +
				`"severity":"ERROR","location":{"file":"ex_0001.dart","range":{"start":{"line":1}}},` +
				`"problemMessage":"Undefined name"}]}`,
		},
		exit: map[string]int{"tsgo": 2, "ruff": 1, "dart": 3},
	}
	examples := []Example{
		tsExample("repo.load();"),
		{Lang: Python, Text: "print(x)", Locate: at},
		{Lang: Dart, Text: "void f() { g(); }", Locate: at},
	}
	if got := Run(fake.options(t.TempDir()), examples); len(got) != 0 {
		t.Errorf("problems = %q, want none for unresolved names", got)
	}
}

func dartDiagnostic(code string) string {
	return `{"version":1,"diagnostics":[{"code":"` + code + `","severity":"ERROR",` +
		`"location":{"file":"ex_0001.dart","range":{"start":{"line":1}}},"problemMessage":"m"}]}`
}

func TestRunRetriesStatementsAsABody(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		retry   string
		want    int
		wantDir string
	}{
		{"statements pass as a body", `{"version":1,"diagnostics":[]}`, 0, "dart-body"},
		{"still broken as a body", dartDiagnostic("expected_token"), 1, "dart-body"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeTools{
				stdout:    map[string]string{"dart": dartDiagnostic("expected_token")},
				stdoutDir: map[string]string{"dart-body": testCase.retry},
				exit:      map[string]int{"dart": 3},
			}
			example := Example{Lang: Dart, Text: "for (;;) {}", Locate: at}
			got := Run(fake.options(t.TempDir()), []Example{example})
			if len(got) != testCase.want {
				t.Errorf("problems = %q, want %d", got, testCase.want)
			}
			last := fake.calls[len(fake.calls)-1]
			if filepath.Base(last.Dir) != testCase.wantDir {
				t.Errorf("last run in %q, want %q", last.Dir, testCase.wantDir)
			}
		})
	}
}
