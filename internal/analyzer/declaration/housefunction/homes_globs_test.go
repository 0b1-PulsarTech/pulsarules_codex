package housefunction

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type homeGlobCase struct {
	name       string
	files      map[string]string
	home       string
	wantIssues []string
	wantExport string
	wantKey    exportKey
}

func homeGlobCases() []homeGlobCase {
	return []homeGlobCase{
		{
			"go home skips test files",
			map[string]string{
				"lib/box/box.go":       "package box\n\nfunc Open() {}\n",
				"lib/box/main_test.go": "package box\n\nfunc TestMain() {}\nfunc Helper() {}\n",
			},
			"lib/box/*.go", nil, "lib/box/box.go",
			exportKey{language.Go, "Open"},
		},
		{
			"go home glob matching only test files",
			map[string]string{
				"lib/box/main_test.go": "package box\n\nfunc TestMain() {}\n",
			},
			"lib/box/*_test.go",
			[]string{`homes: entry 0: no file matches "lib/box/*_test.go"`},
			"",
			exportKey{},
		},
		{
			"js home test file remains a home",
			map[string]string{
				"web/test/harness/wait.mjs": "export function waitFor() {}\n",
			},
			"web/test/harness/wait.mjs", nil, "web/test/harness/wait.mjs",
			exportKey{language.TypeScript, "waitFor"},
		},
		{
			"glob with constants-only sibling is clean",
			map[string]string{
				"web/kit/wait.mjs":  "export function waitFor() {}\n",
				"web/kit/roles.mjs": "export const roles = [];\n",
			},
			"web/kit/*.mjs", nil, "web/kit/wait.mjs",
			exportKey{language.TypeScript, "waitFor"},
		},
		{
			"glob with no exported function is one problem",
			map[string]string{
				"web/kit/wait.mjs":  "export const value = 1;\n",
				"web/kit/roles.mjs": "export const roles = [];\n",
			},
			"web/kit/*.mjs",
			[]string{`homes: entry 0: "web/kit/*.mjs" exports no function`},
			"",
			exportKey{},
		},
		{
			"single file with no function keeps its path",
			map[string]string{
				"web/x.mjs": "export const value = 1;\n",
			},
			"web/x.mjs",
			[]string{`homes: entry 0: "web/x.mjs" exports no function`},
			"",
			exportKey{},
		},
		{
			"unreadable file plus exporting file",
			map[string]string{
				"web/kit/bad.mjs":  "const = ;\n",
				"web/kit/good.mjs": "export function waitFor() {}\n",
			},
			"web/kit/*.mjs",
			[]string{`homes: entry 0: "web/kit/bad.mjs" could not be read`},
			"web/kit/good.mjs",
			exportKey{language.TypeScript, "waitFor"},
		},
		{
			"unreadable file with no exporter reports only read",
			map[string]string{
				"web/kit/bad.mjs":   "const = ;\n",
				"web/kit/roles.mjs": "export const roles = [];\n",
			},
			"web/kit/*.mjs",
			[]string{`homes: entry 0: "web/kit/bad.mjs" could not be read`},
			"",
			exportKey{},
		},
	}
}

func TestLoadHomes_GlobCases(t *testing.T) {
	t.Parallel()

	testCases := homeGlobCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextWith(t, testCase.files)
			homes, issues := loadHomes(ctx, []banlist.Entry{{Name: testCase.home}})
			if !slices.Equal(issues, testCase.wantIssues) {
				t.Fatalf("issues = %q, want %q", issues, testCase.wantIssues)
			}
			if testCase.wantExport == "" {
				return
			}
			if len(homes) != 1 {
				t.Fatalf("homes = %+v, want one", homes)
			}
			if got := homes[0].exports[testCase.wantKey]; got != testCase.wantExport {
				t.Fatalf("exports[%+v] = %q, want %q", testCase.wantKey, got, testCase.wantExport)
			}
		})
	}
}

func TestAnalyze_GoHomeSkipsTestFiles(t *testing.T) {
	t.Parallel()

	const (
		home    = "lib/box/*.go"
		changed = "internal/other/other_test.go"
	)
	files := map[string]string{
		"lib/box/box.go":       "package box\n\nfunc Open() {}\n",
		"lib/box/main_test.go": "package box\n\nfunc TestMain() {}\nfunc Helper() {}\n",
		changed:                "package other\n\nfunc TestMain() {}\nfunc Helper() {}\nfunc Open() {}\n",
	}
	got := findingsOf(t, files, singleHome(home))
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1: %v", len(got), spots(got))
	}
	hit := got[0]
	want := NewAnalyzer().reporter.At(
		changed, 5, "func Open is already exported by lib/box/box.go", defaultSuggestion,
	)
	if hit != want {
		t.Fatalf("finding = %+v, want %+v", hit, want)
	}
}
