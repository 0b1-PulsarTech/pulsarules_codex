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

const integrationFile = "//go:build integration\n\npackage dep\n"

func projectDir(t *testing.T, extra map[string]string) string {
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
	above   []string
	extra   map[string]string
	changed []string
	outside []string
	renames []pass.Rename
	want    []string
	gaps    []string
}

func (testCase selectCase) context(t *testing.T) *pass.Context {
	t.Helper()

	project := projectDir(t, testCase.extra)
	return &pass.Context{
		ProjectDir:   project,
		ChangedFiles: fileChanges(testCase.changed), StagedRenames: testCase.renames,
		Outside:   fileChanges(testCase.outside),
		Workspace: source.NewProvider(project, source.SkipSet{}),
	}
}

func (testCase selectCase) run(ctx *pass.Context) Selection {
	return Select(ctx, Workspace{
		Uses:       testCase.uses,
		Above:      testCase.above,
		ConfigPath: filepath.Join(ctx.ProjectDir, ".golangci.yml"),
	})
}

func (testCase selectCase) check(t *testing.T) {
	t.Helper()

	ctx := testCase.context(t)
	got := testCase.run(ctx)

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
			name: "only the changed package is linted", uses: workspace,
			changed: []string{"dep/dep.go"}, want: []string{".: dep"},
		},
		{
			name: "a removed package leaves nothing to lint", uses: workspace,
			changed: []string{"gone/gone.go"},
		},
		{
			name: "a renamed file changes the package it left", uses: workspace,
			extra:   map[string]string{"new/new.go": "package new\n"},
			changed: []string{"new/new.go"},
			renames: []pass.Rename{{OldPath: "dep/old.go", NewPath: "new/new.go"}},
			want:    []string{".: dep new"},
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

	workspace := []string{".", "./mod"}
	testCases := []selectCase{
		{
			name: "Go changes outside the selected modules are named", uses: workspace,
			changed: []string{"dep/dep.go"}, want: []string{".: dep"},
			outside: []string{"mod/in/in.go", "go.work", "readme.md"},
			gaps:    []string{"the lint of changed files outside --module: go.work, mod/in/in.go"},
		},
		{
			name: "with every change outside the compile check is named too", uses: workspace,
			outside: []string{"mod/in/in.go", "dep/testdata/page.html"},
			gaps: []string{
				"the lint and the compile check of changed files outside --module: " +
					"dep/testdata/page.html, mod/in/in.go",
			},
		},
		{
			name: "module files are left to the compile check", uses: workspace,
			changed: []string{"go.mod", "mod/go.sum", "go.work", "old/go.mod"},
		},
		{
			name: "a linter config change is named", uses: workspace,
			changed: []string{".golangci.yml"},
			gaps: []string{
				"the lint of packages with no changed file, after a change to: .golangci.yml",
			},
		},
		{
			name: "a file for another platform is named", uses: workspace,
			extra:   map[string]string{"dep/dep_plan9.go": "package dep\n"},
			changed: []string{"dep/dep_plan9.go"}, want: []string{".: dep"},
			gaps: []string{"changed files no build on this platform reads: dep/dep_plan9.go"},
		},
		{
			name: "a file behind a tag is left to the compile check", uses: workspace,
			extra:   map[string]string{"dep/int_test.go": integrationFile},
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

	project := projectDir(t, nil)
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
