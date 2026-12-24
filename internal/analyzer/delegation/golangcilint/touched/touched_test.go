package touched

import (
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func workspaceDir(t *testing.T, extra map[string]string) string {
	t.Helper()

	project := t.TempDir()
	files := map[string]string{
		"go.mod":               "module acme\n",
		"dep/dep.go":           "package dep\n",
		"use/use.go":           "package use\n\nimport \"acme/dep\"\n",
		"far/far.go":           "package far\n\nimport \"acme/use\"\n",
		"mod/go.mod":           "module acme/mod\n",
		"mod/in/in.go":         "package in\n\nimport \"acme/dep\"\n",
		"said/said.go":         "package said\n\nconst text = `\"acme/dep\"`\n",
		"dep/testdata/case.go": "package dep\n",
	}
	maps.Copy(files, extra)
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

func fileChanges(names []string) []pass.FileChange {
	changes := make([]pass.FileChange, 0, len(names))
	for _, name := range names {
		changes = append(changes, pass.FileChange{Path: name, Extension: path.Ext(name)})
	}
	return changes
}

func describe(modules []Module) []string {
	lines := make([]string, 0, len(modules))
	for _, module := range modules {
		line := module.Dir + ": " + strings.Join(module.Packages, " ")
		if module.IsWhole {
			line += " (whole)"
		}
		if module.IsIsolated {
			line += " (isolated)"
		}
		lines = append(lines, line)
	}
	return lines
}

type selectCase struct {
	name    string
	uses    []string
	extra   map[string]string
	changed []string
	outside []string
	renames []pass.Rename
	scope   pass.ModuleScope
	want    []string
	gaps    []string
}

func (testCase selectCase) check(t *testing.T) {
	t.Helper()

	project := workspaceDir(t, testCase.extra)
	ctx := &pass.Context{
		ProjectDir: project, Modules: testCase.scope,
		ChangedFiles: fileChanges(testCase.changed), StagedRenames: testCase.renames,
		Outside:   fileChanges(testCase.outside),
		Workspace: source.NewProvider(project, source.SkipSet{}),
	}

	got := Select(ctx, Workspace{
		Uses: testCase.uses, ConfigPath: filepath.Join(project, ".golangci.yml"),
	})

	if lines := describe(got.Modules); !slices.Equal(lines, testCase.want) {
		t.Errorf("modules = %q, want %q", lines, testCase.want)
	}
	if gaps := ctx.Gaps.Items(); !slices.Equal(gaps, testCase.gaps) {
		t.Errorf("gaps = %q, want %q", gaps, testCase.gaps)
	}
}

func TestSelect(t *testing.T) {
	t.Parallel()

	workspace := []string{".", "./mod"}
	testCases := []selectCase{
		{
			name: "a changed package brings its direct importers", uses: workspace,
			changed: []string{"dep/dep.go"}, want: []string{".: dep use", "mod: mod/in"},
		},
		{
			name: "a test file changes no importer", uses: workspace,
			extra:   map[string]string{"dep/dep_test.go": "package dep\n"},
			changed: []string{"dep/dep_test.go"}, want: []string{".: dep"},
		},
		{
			name: "a removed package still brings its importers", uses: workspace,
			extra:   map[string]string{"use/more.go": "package use\n\nimport \"acme/gone\"\n"},
			changed: []string{"gone/gone.go"}, want: []string{".: use"},
		},
		{
			name: "a renamed file changes the package it left", uses: workspace,
			extra:   map[string]string{"new/new.go": "package new\n"},
			changed: []string{"new/new.go"},
			renames: []pass.Rename{{OldPath: "dep/old.go", NewPath: "new/new.go"}},
			want:    []string{".: dep new use", "mod: mod/in"},
		},
		{
			name: "testdata and other files are not packages", uses: workspace,
			changed: []string{"dep/testdata/case.go", "dep/readme.md"},
		},
		{
			name:    "a nested module without a go.work is linted on its own",
			changed: []string{"mod/in/in.go"}, want: []string{"mod: mod/in (isolated)"},
		},
		{
			name: "a module the go.work leaves out is linted on its own", uses: []string{"."},
			changed: []string{"mod/in/in.go"}, want: []string{"mod: mod/in (isolated)"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			testCase.check(t)
		})
	}
}

func TestSelect_NamesWhatItCannotCover(t *testing.T) {
	t.Parallel()

	const tagged = "//go:build integration\n\npackage dep\n"
	workspace := []string{".", "./mod"}
	testCases := []selectCase{
		{
			name: "importers outside the selected modules are named", uses: workspace,
			scope:   pass.ModuleScope{Selected: []string{"."}, Others: []string{"mod"}},
			changed: []string{"dep/dep.go"}, want: []string{".: dep use"},
			gaps: []string{"packages outside --module that import a changed one: mod/in"},
		},
		{
			name: "Go changes outside the selected modules are named", uses: workspace,
			outside: []string{"mod/in/in.go", "go.work", "readme.md"},
			gaps:    []string{"changed files outside --module: go.work, mod/in/in.go"},
		},
		{
			name: "a go.mod change takes the whole module", uses: []string{"."},
			changed: []string{"go.mod"}, want: []string{".:  (whole)"},
		},
		{
			name: "a go.mod change may move the versions of the workspace", uses: workspace,
			changed: []string{"mod/go.mod"}, want: []string{"mod:  (whole)"},
			gaps: []string{"the other go.work modules, after a go.mod change: mod/go.mod"},
		},
		{
			name: "a removed module is named", uses: workspace, changed: []string{"old/go.mod"},
			gaps: []string{"the importers of a removed module: old"},
		},
		{
			name: "workspace and linter config changes are named", uses: workspace,
			changed: []string{"go.work", ".golangci.yml"},
			gaps: []string{
				"the packages with no changed file, after a change to: .golangci.yml",
				"the packages with no changed file, after a change to: go.work",
			},
		},
		{
			name: "files behind build tags are named", uses: workspace,
			extra: map[string]string{
				"dep/int_test.go": tagged,
				"far/int_test.go": tagged + "\nimport \"acme/dep\"\n",
			},
			changed: []string{"dep/dep.go", "dep/int_test.go"},
			want:    []string{".: dep use", "mod: mod/in"},
			gaps: []string{
				"changed files the build tags leave out: dep/int_test.go",
				"files the build tags leave out that import a changed package: far/int_test.go",
			},
		},
		{
			name: "the linter config may set the build tags", uses: workspace,
			extra: map[string]string{
				"dep/int_test.go": tagged, ".golangci.yml": "run:\n  build-tags: [integration]\n",
			},
			changed: []string{"dep/int_test.go"}, want: []string{".: dep"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			testCase.check(t)
		})
	}
}

func TestSelect_NoModule(t *testing.T) {
	t.Parallel()

	project := workspaceDir(t, nil)
	if err := os.Remove(filepath.Join(project, "go.mod")); err != nil {
		t.Fatal(err)
	}
	ctx := &pass.Context{ProjectDir: project, ChangedFiles: fileChanges([]string{"dep/dep.go"})}

	got := Select(ctx, Workspace{})

	want := []string{"Go files outside any module: dep/dep.go"}
	if gaps := ctx.Gaps.Items(); len(got.Modules) != 0 || !slices.Equal(gaps, want) {
		t.Fatalf("modules = %+v, gaps = %q, want none and %q", got.Modules, gaps, want)
	}
}
