package markdownlink

import (
	"fmt"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func pages() map[string]string {
	return map[string]string{
		"README.md": "[gate](docs/gate.md#exit-codes)\n[gone](docs/gone.md)\n" +
			"[dir](docs/) [up](../other/x.md) [self](#top)\n# Top\n",
		"docs/gate.md":   "# Exit codes\n[r](../README.md#nope)\n[code](../main.go#L3)\n[g](guide)\n",
		"docs/guide.md":  "ok\n",
		"main.go":        "package main\n",
		"vendor/lib.md":  "[x](missing.md)\n",
		"docs/index.md":  "[api](api/)\n[lines](gate.md#L2-L4)\n",
		"docs/other.txt": "[x](missing.md)\n",
	}
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	const (
		gone = `README.md:2: link "docs/gone.md" names no file in this repository`
		nope = `docs/gate.md:2: link "../README.md#nope" names no heading of README.md`
	)
	testCases := []struct {
		name    string
		changed []string
		renames []pass.Rename
		want    []string
	}{
		{
			"both pages",
			[]string{"README.md", "docs/gate.md", "vendor/lib.md"},
			nil,
			[]string{gone, nope},
		},
		{
			"an untouched page answers for a changed heading",
			[]string{"README.md"},
			nil,
			[]string{gone, nope},
		},
		{
			"an untouched page answers for a removed target",
			[]string{"docs/gone.md"},
			nil,
			[]string{gone},
		},
		{
			"a staged rename removes its old name",
			[]string{"docs/guide.md"},
			[]pass.Rename{{OldPath: "docs/gone.md", NewPath: "docs/guide.md"}},
			[]string{gone},
		},
		{
			"an untouched page answers for a removed directory",
			[]string{"docs/api/old.go"},
			nil,
			[]string{`docs/index.md:1: link "api/" names no file in this repository`},
		},
		{"code alone breaks no link", []string{"main.go"}, nil, nil},
		{"nothing changed", nil, nil, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			tree := fstest.MapFS{}
			for name, body := range pages() {
				tree[name] = &fstest.MapFile{Data: []byte(body)}
			}
			skips := source.NewSkipSet([]string{"vendor"})
			ctx := &pass.Context{
				Sources: source.NewFSProvider(tree, "", skips), Skips: skips,
				StagedRenames: testCase.renames,
			}
			for _, name := range testCase.changed {
				ctx.ChangedFiles = append(ctx.ChangedFiles, pass.FileChange{
					Path: name, Extension: language.Extension(name),
				})
			}
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, fmt.Sprintf("%s:%d: %s", hit.File, hit.Line, hit.Message))
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Analyze() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_Analyze_NoSources(t *testing.T) {
	t.Parallel()

	ctx := &pass.Context{ChangedFiles: []pass.FileChange{{Path: "a.md", Extension: ".md"}}}
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Errorf("Analyze() = %+v, want none", got)
	}
}
