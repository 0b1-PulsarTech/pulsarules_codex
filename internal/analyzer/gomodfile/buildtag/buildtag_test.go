package buildtag

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func contextOf(tree map[string]string, params pass.ParamSet) *pass.Context {
	contents := fstest.MapFS{}
	for path, text := range tree {
		contents[path] = &fstest.MapFile{Data: []byte(text)}
	}
	return &pass.Context{
		Sources: source.NewFSProvider(contents, "", source.SkipSet{}),
		Skips:   source.NewSkipSet([]string{"vendor"}),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}
}

func tagged(expr string) string {
	return "//go:build " + expr + "\n\npackage a\n"
}

func tagParams(tags ...any) pass.ParamSet { return pass.ParamSet{"tags": tags} }

type analyzeCase struct {
	name   string
	tree   map[string]string
	params pass.ParamSet
	want   []string
}

func analyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "uncovered tag is reported at its first file",
			tree: map[string]string{
				"a/store_integration_test.go": tagged("integration"),
				"b/other_test.go":             tagged("integration"),
			},
			params: tagParams("e2e"),
			want: []string{
				`a/store_integration_test.go:1: build tag "integration" is not compiled by the gate`,
			},
		},
		{
			name:   "covered tag is silent",
			tree:   map[string]string{"a/x_test.go": tagged("integration")},
			params: tagParams("integration"),
		},
		{
			name:   "idle without the tags param",
			tree:   map[string]string{"a/x_test.go": tagged("integration")},
			params: pass.ParamSet{},
		},
		{
			name: "platform and toolchain tags are not custom",
			tree: map[string]string{
				"a/x.go": tagged("(linux || windows) && amd64 && !cgo && go1.22 && unix && race"),
			},
			params: tagParams("e2e"),
		},
		{
			name:   "negated tag is compiled by default",
			tree:   map[string]string{"a/x.go": tagged("!integration")},
			params: tagParams("e2e"),
		},
		{
			name:   "expression reports each uncovered tag once",
			tree:   map[string]string{"a/x.go": tagged("integration && (e2e || slow)")},
			params: tagParams("e2e"),
			want: []string{
				`a/x.go:1: build tag "integration" is not compiled by the gate`,
				`a/x.go:1: build tag "slow" is not compiled by the gate`,
			},
		},
		{
			name:   "constraint after the package clause is ignored",
			tree:   map[string]string{"a/x.go": "package a\n\n//go:build integration\n"},
			params: tagParams("e2e"),
		},
		{
			name:   "line after a licence comment still counts",
			tree:   map[string]string{"a/x.go": "// Copyright\n\n//go:build slow\n\npackage a\n"},
			params: tagParams("e2e"),
			want:   []string{`a/x.go:3: build tag "slow" is not compiled by the gate`},
		},
		{
			name:   "malformed constraint is skipped",
			tree:   map[string]string{"a/x.go": "//go:build (\n\npackage a\n"},
			params: tagParams("e2e"),
		},
		{
			name:   "non-go files are ignored",
			tree:   map[string]string{"a/x.txt": tagged("integration")},
			params: tagParams("e2e"),
		},
	}
}

func legacyCases() []analyzeCase {
	return []analyzeCase{
		{
			name:   "bom before the constraint does not hide it",
			tree:   map[string]string{"a/bom.go": "\xef\xbb\xbf//go:build bomtag\n\npackage a\n"},
			params: tagParams("e2e"),
			want:   []string{`a/bom.go:1: build tag "bomtag" is not compiled by the gate`},
		},
		{
			name:   "legacy plus build line counts",
			tree:   map[string]string{"a/legacy.go": "// +build slow\n\npackage a\n"},
			params: tagParams("e2e"),
			want:   []string{`a/legacy.go:1: build tag "slow" is not compiled by the gate`},
		},
		{
			name: "legacy lines are anded and go build wins when present",
			tree: map[string]string{
				"a/both.go":    "//go:build e2e\n// +build slow\n\npackage a\n",
				"a/legacy2.go": "// +build one\n// +build two\n\npackage a\n",
			},
			params: tagParams("e2e"),
			want: []string{
				`a/legacy2.go:1: build tag "one" is not compiled by the gate`,
				`a/legacy2.go:1: build tag "two" is not compiled by the gate`,
			},
		},
		{
			name:   "constraint inside a leading block comment is ignored",
			tree:   map[string]string{"a/blk.go": "/*\n//go:build inblock\n*/\n\npackage a\n"},
			params: tagParams("e2e"),
		},
		{
			name: "constraint after a closed block comment counts",
			tree: map[string]string{
				"a/lic.go": "/* licence */\n//go:build afterblock\n\npackage a\n",
				"a/one.go": "/* a */ /* b */\n//go:build oneline\n\npackage a\n",
			},
			params: tagParams("e2e"),
			want: []string{
				`a/lic.go:2: build tag "afterblock" is not compiled by the gate`,
				`a/one.go:2: build tag "oneline" is not compiled by the gate`,
			},
		},
		{
			name:   "crlf line endings still parse",
			tree:   map[string]string{"a/crlf.go": "//go:build slow\r\n\r\npackage a\r\n"},
			params: tagParams("e2e"),
			want:   []string{`a/crlf.go:1: build tag "slow" is not compiled by the gate`},
		},
		{
			name:   "code before the constraint ends the header",
			tree:   map[string]string{"a/late.go": "var x int\n//go:build slow\n"},
			params: tagParams("e2e"),
		},
	}
}

func headerCases() []analyzeCase {
	return []analyzeCase{
		{
			name:   "tools tag is exempt by default",
			tree:   map[string]string{"tools/tools.go": tagged("tools")},
			params: tagParams("e2e"),
		},
		{
			name:   "exempt param replaces the default",
			tree:   map[string]string{"tools/tools.go": tagged("tools"), "a/x.go": tagged("slow")},
			params: pass.ParamSet{"tags": []any{"e2e"}, "exempt": []any{"slow"}},
			want:   []string{`tools/tools.go:1: build tag "tools" is not compiled by the gate`},
		},
		{
			name:   "disjunction that builds by default is silent",
			tree:   map[string]string{"a/x.go": tagged(runtime.GOOS + " || integration")},
			params: tagParams("e2e"),
		},
		{
			name:   "negation disjunction that builds by default is silent",
			tree:   map[string]string{"a/x.go": tagged("!a || b")},
			params: tagParams("e2e"),
		},
		{
			name:   "gate tag satisfies a conjunction",
			tree:   map[string]string{"a/x.go": tagged("e2e && integration")},
			params: tagParams("e2e"),
			want:   []string{`a/x.go:1: build tag "integration" is not compiled by the gate`},
		},
		{
			name:   "foreign platform plus custom tag is still reported",
			tree:   map[string]string{"a/x.go": tagged("plan9 && integration")},
			params: tagParams("e2e"),
			want:   []string{`a/x.go:1: build tag "integration" is not compiled by the gate`},
		},
		{
			name:   "tags of the full arch list are toolchain tags",
			tree:   map[string]string{"a/x.go": tagged("ppc && riscv && netgo && timetzdata")},
			params: tagParams("e2e"),
		},
		{
			name:   "vendored files are skipped",
			tree:   map[string]string{"vendor/x/y.go": tagged("slow")},
			params: tagParams("e2e"),
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(analyzeCases(), headerCases(), legacyCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			found := NewAnalyzer().Analyze(contextOf(testCase.tree, testCase.params))
			got := make([]string, 0, len(found))
			for _, item := range found {
				got = append(got, fmt.Sprintf("%s:%d: %s", item.File, item.Line, item.Message))
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

type unreadable struct{ source.Provider }

func (unreadable) Read(string) ([]byte, bool) { return nil, false }

func (unreadable) Walk(visit func(path, ext string) bool) { visit("a/x.go", ".go") }

func TestAnalyze_NoSourcesOrUnreadable(t *testing.T) {
	t.Parallel()

	params := pass.ParamSet{"tags": []any{"e2e"}}
	testCases := []struct {
		name    string
		sources source.Provider
	}{
		{"nil sources", nil},
		{"unreadable file", unreadable{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := &pass.Context{
				Sources: testCase.sources,
				Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
					ID: {Enabled: true, Params: params},
				}},
			}
			if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
				t.Fatalf("findings = %v, want none", got)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	if got.ID != ID || !slices.Equal(got.ParamNames(), []string{"tags", "exempt"}) {
		t.Fatalf("Describe() = %+v", got)
	}
}
