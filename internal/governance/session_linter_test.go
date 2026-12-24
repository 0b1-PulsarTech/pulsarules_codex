package governance

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func linterWorkspace(t *testing.T) string {
	t.Helper()

	project := t.TempDir()
	files := map[string]string{
		"go.work":            "go 1.27\n\nuse (\n\t./one\n\t./two\n)\n",
		"one/go.mod":         "module example.test/one\n",
		"one/acme/acme.go":   "package acme\n",
		"one/other/other.go": "package other\n",
		"two/go.mod":         "module example.test/two\n",
		"two/two.go":         "package two\n",
	}
	for name, content := range files {
		path := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func recordingVXC(t *testing.T, record string) string {
	t.Helper()

	stub := filepath.Join(t.TempDir(), "vxc")
	script := "#!/bin/sh\nfor arg do last=$arg; done\n" +
		"[ \"$GOWORK\" = off ] && last=\"$last off\"\n" +
		"printf '%s %s\\n' \"$(pwd)\" \"$last\" >> '" + record + "'\nprintf '[]\\n'\n"
	syscall.ForkLock.Lock()
	defer syscall.ForkLock.Unlock()
	if err := os.WriteFile(stub, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return stub
}

func TestSession_AnalyzeLintsOnlyTheChangedPackages(t *testing.T) {
	t.Parallel()

	oneFile := &vcs.Status{Changes: []vcs.Change{{Path: "one/acme/acme.go", Extension: ".go"}}}
	testCases := []struct {
		name string
		req  Request
		want string
	}{
		{
			name: "one changed package reaches vxc alone",
			req:  Request{Scope: ScopeChanged, Status: oneFile},
			want: "one ./acme",
		},
		{name: "no changed file runs no linter", req: Request{
			Scope: ScopeChanged, Status: &vcs.Status{},
		}},
		{name: "the hook runs no linter", req: Request{
			Scope: ScopeChanged, Status: oneFile, Origin: OriginHook,
		}},
		{name: "every file runs no linter", req: Request{
			Scope: ScopeChanged, Status: oneFile, Files: FileSetAll,
		}},
		{
			name: "full still lints every module",
			req:  Request{Scope: ScopeFull, Status: oneFile},
			want: "one ./...\ntwo ./...",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			project := linterWorkspace(t)
			record := filepath.Join(t.TempDir(), "calls")
			linter := golangcilint.Selection{
				Runner: golangcilint.RunnerVXC, VXCPath: recordingVXC(t, record),
			}
			repo := &goldenRepo{root: project}

			NewSession(repo, nil, testCatalog(t), config.Defaults()).
				WithLinter(linter).Analyze(testCase.req)

			calls, err := os.ReadFile(record)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			got := strings.ReplaceAll(strings.TrimSpace(string(calls)), project+"/", "")
			if got != testCase.want {
				t.Fatalf("vxc calls = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestSession_AnalyzeLintsNestedModulesGitDoesNotIgnore(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	vcstest.Init(t, project)
	files := map[string]string{
		".gitignore":     "scratch/\n",
		"go.mod":         "module example.test/root\n",
		"main.go":        "package main\n",
		"build/go.mod":   "module example.test/build\n",
		"build/main.go":  "package main\n",
		"scratch/go.mod": "module example.test/scratch\n",
		"gone/go.mod":    "module example.test/gone\n",
	}
	for name, content := range files {
		path := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	vcstest.Git(t, project, "add", "--all")
	if err := os.Remove(filepath.Join(project, "gone", "go.mod")); err != nil {
		t.Fatal(err)
	}
	repo, err := vcs.Open(project)
	if err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(t.TempDir(), "calls")
	linter := golangcilint.Selection{
		Runner: golangcilint.RunnerVXC, VXCPath: recordingVXC(t, record),
	}

	NewSession(repo, nil, testCatalog(t), config.Defaults()).
		WithLinter(linter).Analyze(Request{Scope: ScopeFull})

	calls, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.ReplaceAll(strings.TrimSpace(string(calls)), repo.Root()+"/", "")
	got = strings.ReplaceAll(got, repo.Root(), ".")
	if want := ". ./...\nbuild ./... off"; got != want {
		t.Fatalf("vxc calls = %q, want %q", got, want)
	}
}

func TestSession_AnalyzeUsesTheGoWorkAboveTheProject(t *testing.T) {
	t.Parallel()

	const imports = "package main\n\nimport \"example.test/lib\"\n\nfunc main() { lib.Do() }\n"
	parent := t.TempDir()
	files := map[string]string{
		"go.work":           "go 1.25\n\nuse (\n\t./app\n\t./app/tools\n\t./lib\n)\n",
		"lib/go.mod":        "module example.test/lib\n\ngo 1.25\n",
		"lib/lib.go":        "package lib\n\nfunc Do() {}\n",
		"app/go.mod":        "module example.test/app\n\ngo 1.25\n",
		"app/main.go":       imports,
		"app/tools/go.mod":  "module example.test/app/tools\n\ngo 1.25\n",
		"app/tools/main.go": imports,
	}
	for name, content := range files {
		path := filepath.Join(parent, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	project := filepath.Join(parent, "app")
	vcstest.Init(t, project)
	repo, err := vcs.Open(project)
	if err != nil {
		t.Fatal(err)
	}
	status := &vcs.Status{Changes: []vcs.Change{
		{Path: "main.go", Extension: ".go"}, {Path: "tools/main.go", Extension: ".go"},
	}}
	testCases := []struct {
		name string
		req  Request
		want string
	}{
		{name: "full", req: Request{Scope: ScopeFull}, want: ". ./...\ntools ./..."},
		{
			name: "changed", req: Request{Scope: ScopeChanged, Status: status},
			want: ". ./.\ntools ./.",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			record := filepath.Join(t.TempDir(), "calls")
			linter := golangcilint.Selection{
				Runner: golangcilint.RunnerVXC, VXCPath: recordingVXC(t, record),
			}

			report := NewSession(repo, nil, testCatalog(t), config.Defaults()).
				WithLinter(linter).Analyze(testCase.req)

			for _, hit := range report.Findings {
				if hit.IsBuildError {
					t.Errorf("build error = %+v", hit)
				}
			}
			calls, readErr := os.ReadFile(record)
			if readErr != nil {
				t.Fatal(readErr)
			}
			got := strings.ReplaceAll(strings.TrimSpace(string(calls)), repo.Root()+"/", "")
			got = strings.ReplaceAll(got, repo.Root(), ".")
			if got != testCase.want {
				t.Fatalf("vxc calls = %q, want %q", got, testCase.want)
			}
		})
	}
}
