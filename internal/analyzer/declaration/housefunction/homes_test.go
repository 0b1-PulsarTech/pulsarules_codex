package housefunction

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestLoadHomes(t *testing.T) {
	t.Parallel()

	waitForKey := exportKey{family: language.TypeScript, name: "waitFor"}
	testCases := []struct {
		name       string
		files      map[string]string
		home       string
		wantPath   string
		wantKey    exportKey
		wantIssues []string
	}{
		{
			name: "reads exported functions and closures",
			files: map[string]string{
				"web/test/harness/wait.mjs": "export function waitFor() {}\n" +
					"export const sleep = () => {};\n",
			},
			home:     "web/test/harness/wait.mjs",
			wantPath: "web/test/harness/wait.mjs",
			wantKey:  waitForKey,
		},
		{
			name: "names the first path alphabetically",
			files: map[string]string{
				"web/test/harness/z.mjs": "export function waitFor() {}\n",
				"web/test/harness/a.mjs": "export function waitFor() {}\n",
			},
			home:     "web/test/harness/*.mjs",
			wantPath: "web/test/harness/a.mjs",
			wantKey:  waitForKey,
		},
		{
			name:       "glob matches no file",
			files:      map[string]string{"src/app.mjs": "export const value = 1;\n"},
			home:       "web/test/harness/wait.mjs",
			wantIssues: []string{`homes: entry 0: no file matches "web/test/harness/wait.mjs"`},
		},
		{
			name:       "home exports no function",
			files:      map[string]string{"web/test/harness/wait.mjs": "export const value = 1;\n"},
			home:       "web/test/harness/wait.mjs",
			wantIssues: []string{`homes: entry 0: "web/test/harness/wait.mjs" exports no function`},
		},
		{
			name:       "home has a syntax error",
			files:      map[string]string{"web/test/harness/wait.mjs": "const = ;\n"},
			home:       "web/test/harness/wait.mjs",
			wantIssues: []string{`homes: entry 0: "web/test/harness/wait.mjs" could not be read`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextWith(t, testCase.files)
			homes, issues := loadHomes(ctx, []banlist.Entry{{Name: testCase.home}})
			if !slices.Equal(issues, testCase.wantIssues) {
				t.Fatalf("issues = %q, want %q", issues, testCase.wantIssues)
			}
			if testCase.wantKey.name == "" {
				return
			}
			if len(homes) != 1 {
				t.Fatalf("homes = %+v, want one", homes)
			}
			if got := homes[0].exports[testCase.wantKey]; got != testCase.wantPath {
				t.Fatalf("exports[%+v] = %q, want %q", testCase.wantKey, got, testCase.wantPath)
			}
		})
	}
}

func TestAnalyze_ConfigProblems(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		param pass.ParamSet
		want  string
	}{
		{
			name:  "no file matches",
			files: map[string]string{"src/app.mjs": "const value = 1;\n"},
			param: singleHome("web/test/harness/wait.mjs"),
			want:  `homes: entry 0: no file matches "web/test/harness/wait.mjs"`,
		},
		{
			name:  "home exports no function",
			files: map[string]string{"web/test/harness/wait.mjs": "export const value = 1;\n"},
			param: singleHome("web/test/harness/wait.mjs"),
			want:  `homes: entry 0: "web/test/harness/wait.mjs" exports no function`,
		},
		{
			name:  "home has a syntax error",
			files: map[string]string{"web/test/harness/wait.mjs": "const = ;\n"},
			param: singleHome("web/test/harness/wait.mjs"),
			want:  `homes: entry 0: "web/test/harness/wait.mjs" could not be read`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := findingsOf(t, testCase.files, testCase.param)
			if len(got) != 1 {
				t.Fatalf("findings = %+v, want one", got)
			}
			hit := got[0]
			want := NewAnalyzer().problem(testCase.want)
			if hit != want {
				t.Fatalf("finding = %+v, want %+v", hit, want)
			}
		})
	}
}

func TestAnalyze_EmptyHomesIsIdle(t *testing.T) {
	t.Parallel()

	const home = "web/test/harness/wait.mjs"
	files := map[string]string{
		home:          "export function waitFor() {}\n",
		"src/app.mjs": "const waitFor = () => {};\n",
	}
	for _, param := range []pass.ParamSet{nil, {paramHomes: []any{}}} {
		if got := findingsOf(t, files, param); len(got) != 0 {
			t.Fatalf("findings = %+v, want none without homes", got)
		}
	}
}
