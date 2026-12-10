package familycheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func familyIndex(tb testing.TB, edits map[string][2]string) *knowledge.Index {
	tb.Helper()

	source := os.DirFS("../../../../knowledge/family/testdata/fixture")
	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, dir := range []string{"rules", "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			tb.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	err := fs.WalkDir(source, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || strings.HasPrefix(path, "golden") {
			return walkErr
		}
		raw, readErr := fs.ReadFile(source, path)
		if readErr != nil {
			return readErr
		}
		if edit, ok := edits[path]; ok {
			if !strings.Contains(string(raw), edit[0]) {
				tb.Fatalf("edit target %q not in %s", edit[0], path)
			}
			raw = []byte(strings.Replace(string(raw), edit[0], edit[1], 1))
		}
		target := filepath.Join(standards, path)
		if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
			return mkErr
		}
		return os.WriteFile(target, raw, 0o644)
	})
	if err != nil {
		tb.Fatalf("copy fixture: %v", err)
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func TestFamilyChecks(t *testing.T) {
	t.Parallel()

	const (
		goFile   = "families/demo/go/demo-go.md"
		baseFile = "families/demo/base.md"
	)
	testCases := []struct {
		name  string
		edits map[string][2]string
		want  string
	}{
		{"clean fixture", nil, ""},
		{
			"anchor inside a code span is ignored",
			map[string][2]string{baseFile: {"[[demo-go#result-form]]", "`[[ghost#x]]`"}},
			"",
		},
		{
			"na fact without a code span",
			map[string][2]string{
				goFile: {
					"N/A: Go APIs return `error` values and",
					"N/A: Go APIs return values and",
				},
			},
			goFile + ":38: N/A fact for \"catch-at-boundary\" names no construct in a code span",
		},
		{
			"code fence in a base",
			map[string][2]string{
				baseFile: {"Past 3 results, name them.", "Past 3 results:\n```go\nx := 1\n```"},
			},
			baseFile + ":20: a family base holds no code fence",
		},
		{
			"broken anchor",
			map[string][2]string{baseFile: {"[[demo-go#result-form]]", "[[demo-go#nope]]"}},
			baseFile + ":12: anchor [[demo-go#nope]] names no concept of rule \"demo-go\"",
		},
		{
			"anchor to an unknown rule",
			map[string][2]string{baseFile: {"[[demo-go#result-form]]", "[[ghost#result-form]]"}},
			"anchor [[ghost#result-form]] names unknown rule \"ghost\"",
		},
		{
			"see target not co-composed",
			map[string][2]string{
				"skills.yaml": {"[demo-go, demo-dart, demo-dart-named]", "[demo-go]"},
			},
			"skill \"demo\" composes \"demo-go\" but not \"demo-dart\" named by its See",
		},
		{
			"see without a target",
			map[string][2]string{
				goFile: {"See: [[demo-dart#log-once]] clause 3", "See: nothing to link"},
			},
			"See in \"log-once\" needs a [[rule]] target",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			problems := Families(familyIndex(t, testCase.edits))
			if testCase.want == "" {
				if len(problems) != 0 {
					t.Fatalf("problems = %v, want none", problems)
				}
				return
			}
			if len(problems) != 1 || !strings.Contains(problems[0], testCase.want) {
				t.Fatalf("problems = %v, want one containing %q", problems, testCase.want)
			}
		})
	}
}

func TestFamilies_EmbeddedIsClean(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if problems := Families(idx); len(problems) != 0 {
		t.Errorf("embedded index should be family-clean, got %v", problems)
	}
}
