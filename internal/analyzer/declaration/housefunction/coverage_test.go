package housefunction

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestAnalyze_OtherLanguageFamilyIsSilent(t *testing.T) {
	t.Parallel()

	const home = "web/test/harness/wait.mjs"
	files := map[string]string{
		home:          "export function waitFor() {}\n",
		"app/copy.py": "def waitFor():\n    pass\n",
		"app/copy.go": "package app\n\nfunc waitFor() {}\n",
	}
	if got := findingsOf(t, files, singleHome(home)); len(got) != 0 {
		t.Fatalf("findings = %+v, want none across language families", got)
	}
}

func TestAnalyze_UnexportedHomeFunctionsAreSilent(t *testing.T) {
	t.Parallel()

	const (
		home    = "web/x.mjs"
		changed = "src/app.mjs"
	)
	testCases := []struct {
		name     string
		homeCode string
		changed  string
	}{
		{
			"unexported function declaration",
			"export function other() {}\nfunction waitFor() {}\n",
			"const waitFor = () => {};\n",
		},
		{
			"unexported constant closure",
			"export function other() {}\nconst waitFor = () => {};\n",
			"function waitFor() {}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := withHome(home, testCase.homeCode, testCase.changed)
			if got := findingsOf(t, files, singleHome(home)); len(got) != 0 {
				t.Fatalf("findings = %+v, want none for an unexported home", got)
			}
		})
	}
}

func TestAnalyze_LetClosureIsReported(t *testing.T) {
	t.Parallel()

	const (
		home    = "web/x.mjs"
		changed = "src/app.mjs"
	)
	files := withHome(home, "export function waitFor() {}\n", "let waitFor = () => {};\n")
	got := spots(findingsOf(t, files, singleHome(home)))
	if !slices.Equal(got, []string{changed + ":1"}) {
		t.Fatalf("findings = %v, want [%s:1]", got, changed)
	}
}

func TestAnalyze_ReadsHomeThroughPathSyntax(t *testing.T) {
	t.Parallel()

	const (
		home    = "web/test/harness/wait.mjs"
		changed = "src/app.mjs"
	)
	full := contextWith(t, withHome(
		home, "export function waitFor() {}\n", "const waitFor = () => {};\n",
	))
	ctx := contextWith(t, map[string]string{changed: "const waitFor = () => {};\n"})
	ctx.Sources = full.Sources
	var requested []string
	ctx.PathSyntax = func(paths []string) *syntax.Cache {
		requested = slices.Clone(paths)
		return full.Syntax
	}
	got := NewAnalyzer().Analyze(configured(ctx, singleHome(home)))
	if len(got) != 1 || got[0].File != changed || got[0].Line != 1 {
		t.Fatalf("findings = %+v, want one on %s:1", got, changed)
	}
	if !slices.Equal(requested, []string{home}) {
		t.Fatalf("PathSyntax paths = %v, want [%s]", requested, home)
	}
}

func TestAnalyze_DefaultSeverityIsWarning(t *testing.T) {
	t.Parallel()

	const home = "web/test/harness/wait.mjs"
	files := withHome(
		home, "export function waitFor() {}\n", "const waitFor = () => {};\n",
	)
	found := findingsOf(t, files, singleHome(home))
	if len(found) != 1 || found[0].Severity.String() != "warning" {
		t.Fatalf("finding severity = %+v, want warning", found)
	}
	const problemHome = "web/x.mjs"
	problems := findingsOf(
		t, map[string]string{problemHome: "export const value = 1;\n"}, singleHome(problemHome),
	)
	if len(problems) != 1 || problems[0].Severity.String() != "warning" {
		t.Fatalf("problem severity = %+v, want warning", problems)
	}
}
