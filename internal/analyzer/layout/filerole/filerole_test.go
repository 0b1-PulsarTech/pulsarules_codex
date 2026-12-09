package filerole

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

const (
	portSource  = "package svc\n\ntype Store interface{ Get() }\n"
	plainSource = "package svc\n\nfunc Run() {}\n"
)

func analyze(
	t *testing.T,
	files map[string]string,
	changed string,
	params pass.ParamSet,
) []finding.Finding {
	t.Helper()

	mapFS := make(fstest.MapFS, len(files))
	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(files))
	for path, src := range files {
		mapFS[path] = &fstest.MapFile{Data: []byte(src)}
		_, _ = cache.Parse(path, []byte(src))
		sources = append(sources, syntax.Source{Path: path, Content: []byte(src)})
	}
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: sources, Module: func() string { return "" },
			Read: func(path string) ([]byte, bool) {
				src, ok := files[path]
				return []byte(src), ok
			},
		},
	)
	classifier := testfile.Defaults()
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:  units,
		Sources: source.NewFSProvider(mapFS, "", source.SkipSet{}),
		ChangedFiles: []pass.FileChange{{
			Path: changed, Extension: ".go", IsTest: classifier.IsTest(changed),
		}},
		TestClassifier: classifier,
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	})
}

type testCase struct {
	name    string
	files   map[string]string
	changed string
	params  pass.ParamSet
	want    string
}

func analyzeCases() []testCase {
	return slices.Concat(flaggedCases(), exemptCases(), constraintCases(), sentinelCases())
}

func flaggedCases() []testCase {
	const (
		errSource   = "package svc\n\nimport \"errors\"\n\nvar ErrGone = errors.New(\"gone\")\n"
		modelSource = "package svc\n\ntype ListRequest struct{ Limit int }\n"
	)
	allRoles := pass.ParamSet{"roles": []any{"ports", "errors", "models"}}
	return []testCase{
		{
			"interface outside ports",
			map[string]string{"svc/service.go": portSource, "svc/b.go": plainSource},
			"svc/service.go", allRoles, "interface Store",
		},
		{
			"interface in ports is fine",
			map[string]string{"svc/ports.go": portSource, "svc/b.go": plainSource},
			"svc/ports.go", allRoles, "",
		},
		{
			"sentinel outside errors",
			map[string]string{"svc/a.go": errSource, "svc/b.go": plainSource},
			"svc/a.go", allRoles, "ErrGone",
		},
		{
			"sentinel in errors is fine",
			map[string]string{"svc/errors.go": errSource, "svc/b.go": plainSource},
			"svc/errors.go", allRoles, "",
		},
		{
			"request outside models",
			map[string]string{"svc/handler.go": modelSource, "svc/b.go": plainSource},
			"svc/handler.go", allRoles, "ListRequest",
		},
		{
			"dto suffix outside models",
			map[string]string{
				"svc/a.go": "package svc\n\ntype UserDTO struct{}\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go",
			allRoles,
			"UserDTO",
		},
		{
			"request in models is fine",
			map[string]string{"svc/models.go": modelSource, "svc/b.go": plainSource},
			"svc/models.go", allRoles, "",
		},
	}
}

func exemptCases() []testCase {
	allRoles := pass.ParamSet{"roles": []any{"ports", "errors", "models"}}
	return []testCase{
		{
			"single-file package exempt",
			map[string]string{"svc/service.go": portSource},
			"svc/service.go", allRoles, "",
		},
		{
			"min_files raised",
			map[string]string{"svc/service.go": portSource, "svc/b.go": plainSource},
			"svc/service.go",
			pass.ParamSet{"roles": "ports", "min_files": 3},
			"",
		},
		{
			"role not listed is idle",
			map[string]string{"svc/service.go": portSource, "svc/b.go": plainSource},
			"svc/service.go",
			pass.ParamSet{"roles": "errors"},
			"",
		},
		{
			"idle without roles",
			map[string]string{"svc/service.go": portSource, "svc/b.go": plainSource},
			"svc/service.go", nil, "",
		},
		{
			"test files are skipped",
			map[string]string{"svc/a_test.go": portSource, "svc/b.go": plainSource},
			"svc/a_test.go", allRoles, "",
		},
		{
			"tests do not count as siblings",
			map[string]string{"svc/service.go": portSource, "svc/b_test.go": plainSource},
			"svc/service.go", allRoles, "",
		},
		{
			"constraint interface is not a port",
			map[string]string{
				"svc/a.go": "package svc\n\ntype Number interface{ ~int | ~int64 }\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go", allRoles, "",
		},
	}
}

func constraintCases() []testCase {
	allRoles := pass.ParamSet{"roles": []any{"ports", "errors", "models"}}
	return []testCase{
		{
			"embedded same-file constraint",
			map[string]string{
				"svc/a.go": "package svc\n\ntype Number interface{ ~int }\n\ntype N interface{ Number }\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go",
			allRoles,
			"",
		},
		{
			"embedded constraint from a sibling file, two levels",
			map[string]string{
				"svc/a.go": "package svc\n\ntype Top interface{ Mid }\n",
				"svc/b.go": "package svc\n\ntype Mid interface{ Number }\n\ntype Number interface{ ~int }\n",
			},
			"svc/a.go",
			allRoles,
			"",
		},
		{
			"embedded interface with a method stays a port",
			map[string]string{
				"svc/a.go":     "package svc\n\ntype Top interface{ Mid }\n",
				"svc/ports.go": "package svc\n\ntype Mid interface{ Get() }\n",
			},
			"svc/a.go", allRoles, "interface Top",
		},
		{
			"bare type element is a constraint",
			map[string]string{
				"svc/a.go": "package svc\n\ntype Num interface{ int }\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go",
			allRoles,
			"",
		},
		{
			"comparable is a constraint",
			map[string]string{
				"svc/a.go": "package svc\n\ntype Key interface{ comparable }\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go",
			allRoles,
			"",
		},
		{
			"qualified constraint element is skipped",
			map[string]string{
				"svc/a.go": "package svc\n\nimport \"cmp\"\n\ntype Ord interface{ cmp.Ordered }\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go", allRoles, "",
		},
		{
			"embedded method interface is still a port",
			map[string]string{
				"svc/a.go": "package svc\n\nimport \"io\"\n\ntype Rd interface{ io.Reader }\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go", allRoles, "interface Rd",
		},
	}
}

func sentinelCases() []testCase {
	allRoles := pass.ParamSet{"roles": []any{"ports", "errors", "models"}}
	return []testCase{
		{
			"multi-name sentinel var",
			map[string]string{
				"svc/a.go": "package svc\n\nimport \"errors\"\n\nvar ErrA, other = errors.New(\"a\"), 1\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go",
			allRoles,
			"ErrA",
		},
		{
			"untyped error var without value",
			map[string]string{
				"svc/a.go": "package svc\n\nvar Err1 error\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go",
			allRoles,
			"",
		},
		{
			"fmt errorf var is not flagged",
			map[string]string{
				"svc/a.go": "package svc\n\nimport \"fmt\"\n\nvar ErrX = fmt.Errorf(\"x\")\n",
				"svc/b.go": plainSource,
			},
			"svc/a.go", allRoles, "",
		},
		{
			"unknown role reported",
			map[string]string{"svc/a.go": plainSource},
			"svc/a.go",
			pass.ParamSet{"roles": "ports, bogus"},
			"bogus",
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range analyzeCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(t, testCase.files, testCase.changed, testCase.params)
			if testCase.want == "" {
				if len(got) != 0 {
					t.Fatalf("got %v, want none", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0].Message, testCase.want) {
				t.Fatalf("got %v, want one finding naming %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NoCache(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("got %d findings, want 0", len(got))
	}
}
