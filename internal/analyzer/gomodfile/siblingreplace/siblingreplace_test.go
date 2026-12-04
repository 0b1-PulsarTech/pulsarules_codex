package siblingreplace

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func goMod(module string, replaces ...string) string {
	text := "module " + module + "\n\ngo 1.26\n"
	for _, old := range replaces {
		text += fmt.Sprintf("\nreplace %s => ../%s\n", old, old[len("acme.test/"):])
	}
	return text
}

func importer(imports ...string) string {
	text := "package x\n\nimport (\n"
	for _, imp := range imports {
		text += fmt.Sprintf("\t_ %q\n", imp)
	}
	return text + ")\n"
}

type testCase struct {
	name   string
	params map[string]any
	files  map[string]string
	want   []string
}

const work = "go 1.26\n\nuse (\n\t./a\n\t./b\n\t./c\n)\n"

func replaceCases() []testCase {
	return []testCase{
		{
			name:  "no go.work means no workspace",
			files: map[string]string{"a/go.mod": goMod("acme.test/a")},
		},
		{
			name: "direct import with a replace",
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": goMod("acme.test/a", "acme.test/b"),
				"a/a.go":   importer("acme.test/b/sub"),
				"b/go.mod": goMod("acme.test/b"),
				"c/go.mod": goMod("acme.test/c"),
			},
		},
		{
			name: "direct import without a replace",
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": goMod("acme.test/a"),
				"a/a.go":   importer("acme.test/b"),
				"b/go.mod": goMod("acme.test/b"),
				"c/go.mod": goMod("acme.test/c"),
			},
			want: []string{
				"error a/go.mod:1: acme.test/a imports sibling acme.test/b (direct) without a replace",
			},
		},
		{
			name: "transitive sibling without a replace",
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": goMod("acme.test/a", "acme.test/b"),
				"a/a.go":   importer("acme.test/b"),
				"b/go.mod": goMod("acme.test/b", "acme.test/c"),
				"b/b.go":   importer("acme.test/c"),
				"c/go.mod": goMod("acme.test/c"),
			},
			want: []string{
				"warning a/go.mod:1: acme.test/a imports sibling acme.test/c (transitive) without a replace",
			},
		},
		{
			name:   "ignored sibling",
			params: map[string]any{"ignore": []string{"acme.test/b"}},
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": goMod("acme.test/a"),
				"a/a.go":   importer("acme.test/b"),
				"b/go.mod": goMod("acme.test/b"),
			},
		},
	}
}

func scopeCases() []testCase {
	return []testCase{
		{
			name: "build and generated members are scanned",
			files: map[string]string{
				"go.work":          "go 1.26\n\nuse (\n\t./build\n\t./generated\n\t./b\n)\n",
				"build/go.mod":     goMod("acme.test/build"),
				"build/main.go":    importer("acme.test/b"),
				"generated/go.mod": goMod("acme.test/generated"),
				"generated/g/g.go": importer("acme.test/b"),
				"b/go.mod":         goMod("acme.test/b"),
			},
			want: []string{
				"error build/go.mod:1: acme.test/build imports sibling acme.test/b (direct) without a replace",
				"error generated/go.mod:1: acme.test/generated imports sibling acme.test/b (direct) without a replace",
			},
		},
		{
			name: "vendor, dot and nested module directories are pruned",
			files: map[string]string{
				"go.work":        work,
				"a/go.mod":       goMod("acme.test/a"),
				"a/vendor/v.go":  importer("acme.test/b"),
				"a/.cache/c.go":  importer("acme.test/b"),
				"a/tools/go.mod": goMod("acme.test/tools"),
				"a/tools/t.go":   importer("acme.test/b"),
				"b/go.mod":       goMod("acme.test/b"),
			},
		},
		{
			name: "findings point at the module line",
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": "// header\n\nmodule acme.test/a\n\ngo 1.26\n",
				"a/a.go":   importer("acme.test/b"),
				"b/go.mod": goMod("acme.test/b"),
			},
			want: []string{
				"error a/go.mod:3: acme.test/a imports sibling acme.test/b (direct) without a replace",
			},
		},
	}
}

func transitiveCases() []testCase {
	return []testCase{
		{
			name: "other module tests do not extend the closure",
			files: map[string]string{
				"go.work":     work,
				"a/go.mod":    goMod("acme.test/a", "acme.test/b"),
				"a/a.go":      importer("acme.test/b"),
				"b/go.mod":    goMod("acme.test/b", "acme.test/c"),
				"b/b_test.go": importer("acme.test/c"),
				"c/go.mod":    goMod("acme.test/c"),
			},
		},
		{
			name: "own tests count for direct imports",
			files: map[string]string{
				"go.work":     work,
				"a/go.mod":    goMod("acme.test/a"),
				"a/a_test.go": importer("acme.test/b"),
				"b/go.mod":    goMod("acme.test/b"),
			},
			want: []string{
				"error a/go.mod:1: acme.test/a imports sibling acme.test/b (direct) without a replace",
			},
		},
	}
}

func skipCases() []testCase {
	return []testCase{
		{
			name: "import cycle terminates",
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": goMod("acme.test/a", "acme.test/b"),
				"a/a.go":   importer("acme.test/b"),
				"b/go.mod": goMod("acme.test/b", "acme.test/a"),
				"b/b.go":   importer("acme.test/a"),
			},
		},
		{
			name: "outside and unreadable members are skipped",
			files: map[string]string{
				"go.work":  "go 1.26\n\nuse (\n\t../out\n\t./gone\n\t./a\n)\n",
				"a/go.mod": goMod("acme.test/a"),
				"a/a.go":   importer("acme.test/b"),
			},
		},
		{
			name:  "malformed go.work is a config finding",
			files: map[string]string{"go.work": "use (\n"},
			want:  []string{"warning go.work:0: go.work cannot be parsed"},
		},
		{
			name: "malformed member go.mod is a config finding",
			files: map[string]string{
				"go.work":  work,
				"a/go.mod": "module\ngo 1.26 extra extra\n",
			},
			want: []string{"warning a/go.mod:0: a/go.mod cannot be parsed"},
		},
		{
			name: "testdata imports are ignored",
			files: map[string]string{
				"go.work":         work,
				"a/go.mod":        goMod("acme.test/a"),
				"a/testdata/t.go": importer("acme.test/b"),
				"b/go.mod":        goMod("acme.test/b"),
			},
		},
	}
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(
		replaceCases(), scopeCases(), transitiveCases(), skipCases(), manifestCases(),
	)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for rel, content := range testCase.files {
				full := filepath.Join(dir, rel)
				if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			ctx := &pass.Context{
				ProjectDir: dir,
				Sources:    source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs())),
				Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
					ID: {Enabled: true, Params: testCase.params},
				}},
			}
			findings := NewAnalyzer().Analyze(ctx)
			got := make([]string, 0, len(findings))
			for _, found := range findings {
				got = append(got, fmt.Sprintf(
					"%s %s:%d: %s", found.Severity, found.File, found.Line, found.Message,
				))
			}
			if fmt.Sprint(got) != fmt.Sprint(testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
