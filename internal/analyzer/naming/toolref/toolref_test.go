package toolref

import (
	"fmt"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func contextOf(tree map[string]string, params pass.ParamSet) *pass.Context {
	contents := fstest.MapFS{}
	changes := make([]pass.FileChange, 0, len(tree))
	for path, text := range tree {
		contents[path] = &fstest.MapFile{Data: []byte(text)}
		changes = append(changes, pass.FileChange{Path: path})
	}
	return &pass.Context{
		ChangedFiles: changes,
		Sources:      source.NewFSProvider(contents, "", source.SkipSet{}),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}
}

type analyzeCase struct {
	name   string
	tree   map[string]string
	params pass.ParamSet
	want   []string
}

func runCases(t *testing.T, testCases []analyzeCase) {
	t.Helper()

	for _, testCase := range testCases {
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

func terms() pass.ParamSet {
	return pass.ParamSet{"terms": []any{"claude", "co-authored-by", "open.ai"}}
}

func TestAnalyze_Matching(t *testing.T) {
	t.Parallel()

	runCases(t, []analyzeCase{
		{
			name:   "term in a comment",
			tree:   map[string]string{"lib/a.dart": "void f() {}\n// Claude wrote this\n"},
			params: terms(),
			want:   []string{`lib/a.dart:2: references "Claude"`},
		},
		{
			name:   "case insensitive whole word with a hyphenated term",
			tree:   map[string]string{"README.md": "Fine.\n\nCo-Authored-By: someone\n"},
			params: terms(),
			want:   []string{`README.md:3: references "Co-Authored-By"`},
		},
		{
			name:   "a word that only contains the term",
			tree:   map[string]string{"lib/a.dart": "final claudeine = 1;\nfinal preclaude = 2;\n"},
			params: terms(),
		},
		{
			name:   "regex metacharacters in a term are literal",
			tree:   map[string]string{"a.txt": "see openXai\nsee open.ai\n"},
			params: terms(),
			want:   []string{`a.txt:2: references "open.ai"`},
		},
		{
			name: "the tool's own directive prefix is not a reference",
			tree: map[string]string{
				"a.go":  "// pulsarules:ignore test-comment\nx = \"// pulsarules:\"\n",
				"b.txt": "pulsarules is great\nclaude: yes\nco-authored-by: a\n",
			},
			params: pass.ParamSet{
				"terms": []any{"claude", "co-authored-by", "pulsarules"},
			},
			want: []string{
				`b.txt:1: references "pulsarules"`,
				`b.txt:2: references "claude"`,
				`b.txt:3: references "co-authored-by"`,
			},
		},
		{
			name:   "a directive prefix does not hide a reference on the same line",
			tree:   map[string]string{"a.go": "// pulsarules:ignore x, written by claude\n"},
			params: pass.ParamSet{"terms": []any{"claude", "pulsarules"}},
			want:   []string{`a.go:1: references "claude"`},
		},
		{
			name:   "one finding per line",
			tree:   map[string]string{"a.txt": "claude and claude\n"},
			params: terms(),
			want:   []string{`a.txt:1: references "claude"`},
		},
	})
}

func TestAnalyze_Scope(t *testing.T) {
	t.Parallel()

	runCases(t, []analyzeCase{
		{
			name:   "no terms is idle",
			tree:   map[string]string{"a.txt": "claude\n"},
			params: nil,
		},
		{
			name:   "exempt file",
			tree:   map[string]string{"tool/denylist.dart": "claude\n", "lib/a.dart": "claude\n"},
			params: pass.ParamSet{"terms": []any{"claude"}, "exempt": []any{"tool/**"}},
			want:   []string{`lib/a.dart:1: references "claude"`},
		},
		{
			name:   "the config file lists the terms and is never judged",
			tree:   map[string]string{".pulsarules.yaml": "terms: [claude]\n"},
			params: terms(),
		},
		{
			name:   "binary content",
			tree:   map[string]string{"logo.png": "\x00claude\n"},
			params: terms(),
		},
		{
			name:   "invalid exempt glob is reported",
			tree:   map[string]string{"a.txt": "fine\n"},
			params: pass.ParamSet{"terms": []any{"claude"}, "exempt": []any{"a//b"}},
			want: []string{
				`.pulsarules.yaml:0: invalid exempt pattern "a//b": compile glob "a//b": empty path segment`,
			},
		},
	})
}
