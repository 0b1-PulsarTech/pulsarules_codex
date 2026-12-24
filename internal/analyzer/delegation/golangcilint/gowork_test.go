package golangcilint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/touched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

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

func packageWorkspace(t *testing.T, workspace string) string {
	t.Helper()

	project := t.TempDir()
	files := map[string]string{
		"go.mod": "module acme\n", "root.go": "", "pkg/acme.go": "", "pkg/sub/sub.go": "",
		"mod/go.mod": "module acme/mod\n", "mod/mod.go": "", "mod/inner/inner.go": "",
		"pkg/testdata/case.go": "",
	}
	if workspace != "" {
		files["go.work"] = workspace
	}
	for name, content := range files {
		target := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func TestPackageTargets(t *testing.T) {
	t.Parallel()

	got := packageTargets("/work", touched.Selection{
		Changed: []string{"one/acme"},
		Modules: []touched.Module{
			{Dir: "one", Packages: []string{"one/acme", "one/use"}},
			{Dir: "tools", Packages: []string{"tools/gen"}, IsIsolated: true},
		},
	})

	calls := make([]string, 0, len(got))
	for _, target := range got {
		call := vxcRunner{}.invocation(target, "")
		calls = append(calls, strings.Join(slices.Concat(
			[]string{call.dir}, call.env, call.args[len(call.args)-max(1, len(target.packages)):],
		), " "))
	}
	want := []string{"/work/one ./acme ./use", "/work/tools GOWORK=off ./gen"}
	if !slices.Equal(calls, want) {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
}

func TestLintTarget_keep(t *testing.T) {
	t.Parallel()

	target := lintTarget{project: packageWorkspace(t, ""), changed: []string{"pkg"}}
	inside := delegated("errcheck", "pkg/acme.go", 1, "m")
	fileless := delegated("errcheck", "", 0, "m")
	below := delegated("errcheck", "pkg/sub/sub.go", 1, "m")
	misplaced := delegated("errcheck", "tools/pkg/acme.go", 1, "m")
	broken := delegated("typecheck", "pkg/sub/sub.go", 1, "m")
	broken.IsBuildError = true

	got := target.keep([]finding.Finding{inside, below, fileless, misplaced, broken})

	if want := []finding.Finding{inside, fileless, misplaced, broken}; !slices.Equal(got, want) {
		t.Fatalf("keep() = %+v, want %+v", got, want)
	}
}

func nestedProject(t *testing.T, above []string, files ...string) string {
	t.Helper()

	project := filepath.Join(t.TempDir(), "app")
	if len(above) > 0 {
		work := "go 1.27\n\nuse (\n" + strings.Join(above, "\n") + "\n)\n"
		path := filepath.Join(filepath.Dir(project), "go.work")
		if err := os.WriteFile(path, []byte(work), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range files {
		content := "package main\n"
		switch filepath.Base(name) {
		case "go.mod":
			content = "module example.test/m\n"
		case "go.work":
			content = "go 1.27\n\nuse ./one\nuse ./two\n"
		}
		target := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func moduleStub(t *testing.T, record string) string {
	t.Helper()

	stub := filepath.Join(t.TempDir(), "golangci-lint")
	writeStub(t, stub, "#!/bin/sh\nfor arg do last=$arg; done\n"+
		"work=-\n[ \"$GOWORK\" = off ] && work=off\n"+
		"printf '%s %s %s\\n' \"$(pwd)\" \"$work\" \"$last\" >> '"+record+"'\n"+
		"[ -e nogo ] && exit 5\ncase \"$(pwd)\" in */empty) exit 5 ;; esac\n"+
		"dir=${last%/...}\ndir=${dir#\"$(pwd)\"}\ndir=${dir#/}\n[ \"$dir\" = . ] && dir=\n"+
		"printf '{\"Issues\":[{\"FromLinter\":\"errcheck\",\"Text\":\"m\","+
		"\"Pos\":{\"Filename\":\"%smain.go\",\"Line\":1}}]}\\n' \"${dir:+$dir/}\"\nexit 1\n")
	return stub
}

type fullRunCase struct {
	name      string
	above     []string
	files     []string
	selected  []string
	wantCalls []string
	wantFiles []string
}

func (testCase fullRunCase) assert(t *testing.T) {
	t.Helper()

	project := nestedProject(t, testCase.above, testCase.files...)
	record := filepath.Join(t.TempDir(), "calls")
	ctx := &pass.Context{
		ProjectDir: project,
		Modules:    pass.ModuleScope{Selected: testCase.selected},
		Workspace: source.NewProvider(
			project, source.NewSkipSet(source.DefaultSkipDirs()),
		),
	}

	hits := NewAnalyzer(moduleStub(t, record), withoutVXC()).Analyze(ctx)

	files := make([]string, 0, len(hits))
	for _, hit := range hits {
		files = append(files, hit.File)
	}
	if !slices.Equal(files, testCase.wantFiles) {
		t.Errorf("files = %q, want %q", files, testCase.wantFiles)
	}
	content, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	calls := strings.Split(strings.TrimSpace(string(content)), "\n")
	for idx, call := range calls {
		call = strings.Replace(call, project+" ", ". ", 1)
		call = strings.TrimPrefix(call, project+"/")
		calls[idx] = strings.ReplaceAll(call, project+"/", "<root>/")
	}
	if !slices.Equal(calls, testCase.wantCalls) {
		t.Errorf("calls = %q, want %q", calls, testCase.wantCalls)
	}
}

func TestAnalyzer_LintsEveryModuleOfAFullRun(t *testing.T) {
	t.Parallel()

	testCases := []fullRunCase{
		{
			name:      "root and nested module without a go.work",
			files:     []string{"go.mod", "main.go", "tools/go.mod", "tools/main.go"},
			wantCalls: []string{". - ./...", "tools off ./..."},
			wantFiles: []string{"main.go", "tools/main.go"},
		},
		{
			name:      "only nested modules and no root go.mod",
			files:     []string{"one/go.mod", "one/main.go", "two/deep/go.mod", "two/deep/main.go"},
			wantCalls: []string{"one off ./...", "two/deep off ./..."},
			wantFiles: []string{"one/main.go", "two/deep/main.go"},
		},
		{
			name: "vendor, testdata, node_modules and hidden modules are not linted",
			files: []string{
				"go.mod", "main.go", "vendor/a/go.mod", "testdata/b/go.mod",
				"node_modules/c/go.mod", ".cache/d/go.mod", "_old/e/go.mod",
			},
			wantCalls: []string{". - ./..."},
			wantFiles: []string{"main.go"},
		},
		{
			name:      "a module with no go file is not a failure",
			files:     []string{"go.mod", "main.go", "empty/go.mod"},
			wantCalls: []string{". - ./...", "empty off ./..."},
			wantFiles: []string{"main.go"},
		},
		{
			name: "a go.work listing every module runs as before",
			files: []string{
				"go.work", "main.go", "one/go.mod", "one/main.go", "two/go.mod", "two/main.go",
			},
			wantCalls: []string{". - <root>/one/...", ". - <root>/two/..."},
			wantFiles: []string{"one/main.go", "two/main.go"},
		},
		{
			name: "a module the go.work leaves out is linted alone",
			files: []string{
				"go.work", "main.go", "one/go.mod", "two/go.mod", "tools/go.mod", "tools/main.go",
			},
			wantCalls: []string{
				". - <root>/one/...", ". - <root>/two/...", "tools off ./...",
			},
			wantFiles: []string{"one/main.go", "two/main.go", "tools/main.go"},
		},
		{
			name:      "a module selection lints only what it names",
			files:     []string{"go.work", "one/go.mod", "two/go.mod", "tools/go.mod"},
			selected:  []string{"one"},
			wantCalls: []string{". - <root>/one/..."},
			wantFiles: []string{"one/main.go"},
		},
		{
			name:  "a go.work above the project that lists modules is used for them",
			above: []string{"./app", "./app/tools"},
			files: []string{
				"go.mod",
				"main.go",
				"lib/go.mod",
				"lib/main.go",
				"tools/go.mod",
				"tools/main.go",
			},
			wantCalls: []string{
				". - ./...", "lib off ./...", ". - <root>/tools/...",
			},
			wantFiles: []string{"main.go", "lib/main.go", "tools/main.go"},
		},
		{
			name:      "a go.work above that leaves the project out keeps the root as it was",
			above:     []string{"./other"},
			files:     []string{"go.mod", "main.go"},
			wantCalls: []string{". - ./..."},
			wantFiles: []string{"main.go"},
		},
		{
			name:      "a root module with no go file beside nested ones is not a failure",
			files:     []string{"go.mod", "nogo", "tools/go.mod", "tools/main.go"},
			wantCalls: []string{". - ./...", "tools off ./..."},
			wantFiles: []string{"tools/main.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.assert(t)
		})
	}
}
