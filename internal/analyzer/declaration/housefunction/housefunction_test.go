package housefunction

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestAnalyze_MessageAndSuggestion(t *testing.T) {
	t.Parallel()

	const (
		home              = "web/test/harness/wait.mjs"
		homeCode          = "export function waitFor() {}\n"
		changed           = "src/app.mjs"
		declaration       = "const waitFor = () => {};\n"
		defaultSuggestion = "import it from there, or rename this one if it does something else"
	)
	testCases := []struct {
		name           string
		files          map[string]string
		param          pass.ParamSet
		wantHome       string
		wantSuggestion string
	}{
		{
			"default suggestion names the home",
			withHome(home, homeCode, changed, declaration), singleHome(home),
			home, defaultSuggestion,
		},
		{
			"entry message becomes the suggestion",
			withHome(home, homeCode, changed, declaration),
			oneHome(home, map[string]any{"message": "use the harness waitFor"}),
			home, "use the harness waitFor",
		},
		{
			"first home path alphabetically wins",
			map[string]string{
				"web/test/harness/z.mjs": "export function waitFor() {}\n",
				"web/test/harness/a.mjs": "export function waitFor() {}\n",
				changed:                  declaration,
			},
			singleHome("web/test/harness/*.mjs"), "web/test/harness/a.mjs", defaultSuggestion,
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
			wantMessage := "func waitFor is already exported by " + testCase.wantHome
			want := NewAnalyzer().reporter.At(
				changed, 1, wantMessage, testCase.wantSuggestion,
			)
			if hit != want {
				t.Fatalf("finding = %+v, want %+v", hit, want)
			}
		})
	}
}

func TestAnalyze_SkipsHomeAllowAndFilesScope(t *testing.T) {
	t.Parallel()

	const (
		home     = "web/test/harness/wait.mjs"
		homeCode = "export function waitFor() {}\n"
		changed  = "src/app.mjs"
		declared = "const waitFor = () => {};\n"
	)
	testCases := []struct {
		name  string
		param pass.ParamSet
		want  []string
	}{
		{
			name:  "allow glob makes it silent",
			param: oneHome(home, map[string]any{"allow": []any{"src/**"}}),
		},
		{
			name:  "files scope inside accuses",
			param: oneHome(home, map[string]any{"files": []any{"src/**"}}),
			want:  []string{changed + ":1"},
		},
		{
			name:  "files scope outside is silent",
			param: oneHome(home, map[string]any{"files": []any{"web/**"}}),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := withHome(home, homeCode, changed, declared)
			got := spots(findingsOf(t, files, testCase.param))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if desc.ID != ID || desc.Rule != "minimalism" {
		t.Fatalf("descriptor = %+v", desc)
	}
	if desc.Severity != "warning" || desc.Summary == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
	if desc.Schema == nil || desc.Needs != needs {
		t.Fatalf("descriptor = %+v", desc)
	}
	wantNeeds := syntax.CapFunctions | syntax.CapNames
	if desc.Needs != wantNeeds {
		t.Fatalf("needs = %v, want %v", desc.Needs, wantNeeds)
	}
	if got := desc.ParamNames(); !slices.Equal(got, []string{paramHomes}) {
		t.Fatalf("params = %v, want %v", got, []string{paramHomes})
	}
}
