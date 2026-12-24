package compile

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/touched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const analyzerID = "golangci-lint/typecheck"

func moduleDir(t *testing.T, files map[string]string) string {
	t.Helper()

	project := t.TempDir()
	files["go.mod"] = "module acme.test\n\ngo 1.24\n"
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

func broken(file string, line int, message string) finding.Finding {
	return finding.Finding{
		AnalyzerID: analyzerID, Severity: finding.SeverityError, Category: finding.CatSyntax,
		File: file, Line: line, Message: message, Tool: tool, IsBuildError: true,
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		tags  []string
		want  []finding.Finding
	}{
		{name: "code that compiles", files: map[string]string{"dep/dep.go": "package dep\n"}},
		{
			name: "a break that passes through a package in between",
			files: map[string]string{
				"dep/dep.go": "package dep\n\ntype Box struct{}\n",
				"use/use.go": "package use\n\nimport \"acme.test/dep\"\n\n" +
					"func Box() dep.Box { return dep.Box{} }\n",
				"top/top.go": "package top\n\nimport \"acme.test/use\"\n\n" +
					"var name = use.Box().Name()\n",
			},
			want: []finding.Finding{broken("top/top.go", 5,
				"use.Box().Name undefined (type dep.Box has no field or method Name)")},
		},
		{
			name: "a missing embedded file",
			files: map[string]string{
				"dep/dep.go": "package dep\n\nimport _ \"embed\"\n\n" +
					"//go:embed q.sql\nvar Query string\n",
			},
			want: []finding.Finding{
				broken("dep/dep.go", 5, "pattern q.sql: no matching files found"),
			},
		},
		{
			name: "a test file behind a tag",
			files: map[string]string{
				"dep/dep_test.go": "//go:build integration\n\npackage dep\n\nvar size int = nil\n",
			},
			tags: []string{"integration"},
			want: []finding.Finding{broken("dep/dep_test.go", 5,
				"cannot use nil as int value in variable declaration")},
		},
		{name: "a module with no package"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{}
			maps.Copy(files, testCase.files)
			ctx := &pass.Context{ProjectDir: moduleDir(t, files)}
			got := Run(ctx, analyzerID, []touched.Build{{
				IsIsolated: true, Patterns: []string{"./..."}, Tags: testCase.tags,
			}})
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Run() = %+v, want %+v", got, testCase.want)
			}
			if gaps := ctx.Gaps.Items(); len(gaps) != 0 {
				t.Errorf("gaps = %q, want none", gaps)
			}
		})
	}
}

func TestRun_NoGoBinary(t *testing.T) {
	project := moduleDir(t, map[string]string{})
	t.Setenv("PATH", t.TempDir())
	ctx := &pass.Context{ProjectDir: project}

	hits := Run(ctx, analyzerID, []touched.Build{{Patterns: []string{"./..."}}})

	gaps := ctx.Gaps.Items()
	if len(hits) != 0 || len(gaps) != 1 || !strings.HasPrefix(gaps[0], "whether the workspace") {
		t.Fatalf("hits = %+v, gaps = %q, want one gap", hits, gaps)
	}
}

func TestParse_KeepsWhatHasNoPlace(t *testing.T) {
	t.Parallel()

	const cycle = "package a\n\timports b from x.go\n\timports a from y.go: import cycle not allowed"
	reporter := finding.NewReporter(analyzerID, finding.SeverityError, finding.CatSyntax)

	got := parse(reporter, "", cycle)

	if want := []finding.Finding{broken("", 0, cycle)}; !slices.Equal(got, want) {
		t.Fatalf("parse() = %+v, want %+v", got, want)
	}
}

func TestGoFlags(t *testing.T) {
	testCases := []struct {
		name    string
		written string
		env     string
		path    string
		want    string
	}{
		{
			name: "what go env -w wrote", written: "-tags=acme", path: os.Getenv("PATH"),
			want: "-tags=acme",
		},
		{
			name: "the environment replaces it", written: "-tags=acme", env: "-tags=other",
			path: os.Getenv("PATH"), want: "-tags=other",
		},
		{name: "without go the environment answers", env: "-tags=other", want: "-tags=other"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			written := filepath.Join(t.TempDir(), "env")
			content := []byte("GOFLAGS=" + testCase.written + "\n")
			if err := os.WriteFile(written, content, 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("GOENV", written)
			t.Setenv("GOFLAGS", testCase.env)
			t.Setenv("PATH", testCase.path)

			if got := GoFlags(t.TempDir()); got != testCase.want {
				t.Fatalf("GoFlags() = %q, want %q", got, testCase.want)
			}
		})
	}
}
