package unusedexport

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type languageCase struct {
	name string
	spec fixtureSpec
	want string
}

func TestAnalyze_ReadsEveryLanguage(t *testing.T) {
	t.Parallel()

	for _, testCase := range languageCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsOf(t, testCase.spec)
			want := []string{}
			if testCase.want != "" {
				want = append(want, testCase.want)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("findings = %v, want %v", got, want)
			}
		})
	}
}

func languageCases() []languageCase {
	return append(append(scriptLanguageCases(), goLanguageCases()...), dartLanguageCases()...)
}

func sourceCase(name, path, content, want string) languageCase {
	return languageCase{
		name: name, spec: fixtureSpec{files: map[string]string{path: content}}, want: want,
	}
}

func filesCase(name string, files map[string]string) languageCase {
	return languageCase{name: name, spec: fixtureSpec{files: files}}
}

func scriptLanguageCases() []languageCase {
	return []languageCase{
		sourceCase(
			"typescript exported interface is unused", "src/a.ts",
			"export interface SliceData {\n  total: number;\n}\n", "src/a.ts:1",
		),
		sourceCase(
			"typescript comment is not a use", "src/a.ts",
			"export interface SliceData {\n  total: number;\n}\n// SliceData\n", "src/a.ts:1",
		),
		filesCase(
			"typescript type imported elsewhere is used",
			map[string]string{
				"src/a.ts": "export type Envelope = {};\n",
				"src/b.ts": "import type { Envelope } from './a';\n",
			},
		),
		sourceCase(
			"typescript type used in its own file is silent", "src/a.ts",
			"export type Shape = { name: string };\nlet value: Shape = { name: '' };\n", "",
		),
		sourceCase(
			"typescript overloaded function repeats its name", "src/a.ts",
			"function pick(value: string): void;\nfunction pick(value: number): void;\n"+
				"export function pick(value: string | number) {}\n", "",
		),
		sourceCase(
			"typescript decorated class is implicit", "src/a.ts",
			"@Component({})\nexport class Panel {}\n", "",
		),
		sourceCase(
			"typescript declaration file is not judged", "src/app.d.ts",
			"export {};\ndeclare global {\n  interface Window2 {}\n}\n", "",
		),
		sourceCase(
			"javascript exported constant is not judged", "src/a.js",
			"export const PulsarulesGovernance = async () => {};\n", "",
		),
		filesCase(
			"svelte module type used in markup is silent",
			map[string]string{
				"src/tag.svelte": "<script module lang=\"ts\">\n" +
					"  export type TagShape = { name: string };\n</script>\n<p>{tag}</p>\n",
				"src/other.svelte": "<p>{TagShape}</p>\n",
			},
		),
		sourceCase(
			"python function is unused", "mod.py",
			"def example_usage():\n    return 1\n", "mod.py:1",
		),
		sourceCase(
			"python class is unused", "mod.py",
			"class SpreadsheetsResponse(BaseModel):\n    pass\n", "mod.py:1",
		),
		sourceCase(
			"python decorated function is implicit", "mod.py",
			"@router.get(\"/x\")\nasync def list_things():\n    return []\n", "",
		),
		sourceCase(
			"python dataclass is still judged", "mod.py",
			"from dataclasses import dataclass\n\n@dataclass\nclass Orphan:\n    name: str\n",
			"mod.py:4",
		),
		sourceCase(
			"python __all__ string is a use", "mod.py",
			"def helper():\n    return 1\n\n__all__ = [\"helper\"]\n", "",
		),
		sourceCase(
			"python private function and class member are silent", "mod.py",
			"class _Box:\n    size = 1\n    def visible(self):\n        pass\n\n"+
				"def _hidden():\n    pass\n", "",
		),
		filesCase(
			"typescript use in broken file still counts",
			map[string]string{
				"src/a.ts": "export interface BrokenUse {\n  total: number;\n}\n",
				"src/b.ts": "const broken = { BrokenUse ???\n",
			},
		),
	}
}

func goLanguageCases() []languageCase {
	return []languageCase{
		sourceCase(
			"go exported function in internal is unused", "internal/x/x.go",
			"package x\n\nfunc Orphan() {}\n", "internal/x/x.go:3",
		),
		sourceCase(
			"go exported function under pkg is public", "pkg/x/x.go",
			"package x\n\nfunc Orphan() {}\n", "",
		),
		filesCase(
			"go exported function used only in a test is silent",
			map[string]string{
				"internal/x/x.go": "package x\n\nfunc HelperFor() {}\n",
				"internal/x/x_test.go": "package x\n\nimport \"testing\"\n\n" +
					"func TestHelper(t *testing.T) {\n\tHelperFor()\n}\n",
			},
		),
		filesCase(
			"go linkname directive is a use",
			map[string]string{
				"internal/x/x.go":    "package x\n\nfunc Orphan() {}\n",
				"internal/x/link.go": "package x\n\n//go:linkname near Orphan\n",
			},
		),
		sourceCase(
			"go exported method field constant and variable are silent", "internal/x/x.go",
			"package x\n\ntype Box struct {\n\tField int\n}\n\n"+
				"func (Box) Method() {}\n\nconst Limit = 1\n\nvar Value = 2\n", "",
		),
	}
}

func dartLanguageCases() []languageCase {
	return []languageCase{
		sourceCase(
			"dart exported class is unused", "lib/a.dart", "class Orphan {}\n", "lib/a.dart:1",
		),
		sourceCase(
			"dart named extension is implicit", "lib/a.dart",
			"extension ContactJson on Contact {\n  String get json => '';\n}\n", "",
		),
		filesCase(
			"dart class cited only in a generated file is silent",
			map[string]string{
				"lib/panel.dart":   "class Panel {}\n",
				"lib/panel.g.dart": "final panelRef = Panel;\n",
			},
		),
	}
}

func TestAnalyze_FindingShape(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		files   map[string]string
		file    string
		message string
	}{
		{
			"type message",
			map[string]string{"src/a.ts": "export interface SliceData {\n  total: number;\n}\n"},
			"src/a.ts", "exported type SliceData is never used",
		},
		{
			"function message",
			map[string]string{"mod.py": "def example_usage():\n    return 1\n"},
			"mod.py", "exported function example_usage is never used",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := runAnalyzer(t, fixtureSpec{files: testCase.files})
			if len(got) != 1 {
				t.Fatalf("findings = %+v, want one", got)
			}
			hit := got[0]
			want := finding.Finding{
				AnalyzerID: ID, Severity: finding.SeverityWarning, Category: hit.Category,
				File: testCase.file, Line: 1, Message: testCase.message,
				Suggestion: "if another repository uses it, list its path under public; " +
					"otherwise delete it",
			}
			if hit != want {
				t.Fatalf("finding = %+v, want %+v", hit, want)
			}
		})
	}
}

func TestAnalyze_Inert(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %+v, want none without sources", got)
	}
}
