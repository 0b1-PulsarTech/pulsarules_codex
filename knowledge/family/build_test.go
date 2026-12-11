package family

import (
	"strings"
	"testing"
)

func TestBuild_RecipeOnly(t *testing.T) {
	t.Parallel()

	const baseBody = "## Applies to\n\nOnly a recipe.\n"
	const langBody = "# Demo\n\n> Summary.\n\n## When\n\n- Always.\n"

	testCases := []struct {
		name    string
		target  string
		wantErr string
	}{
		{name: "a pattern needs no clauses", target: "patterns/domain/demo.md"},
		{name: "a rule needs clauses", target: "rules/demo.md", wantErr: "no ## Clauses section"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base, err := ParseBase("base.md", Source{
				Meta: []byte("family: demo\nlanguages: [go]\n"), Body: baseBody, FirstLine: 1,
			})
			if err != nil {
				t.Fatalf("ParseBase: %v", err)
			}
			lang, err := ParseLang("go/demo.md", Source{
				Meta:      []byte("id: demo\ntarget: " + testCase.target + "\n"),
				Body:      langBody,
				FirstLine: 1,
			})
			if err != nil {
				t.Fatalf("ParseLang: %v", err)
			}
			recipe := &Document{Path: "go/demo.recipe.md", Text: "Recipe text.\n"}
			fam, err := Build(base, []LangFile{{Lang: "go", Doc: lang, Recipe: recipe}})
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("Build error = %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			body := fam.Members[0].Rendered.Body
			if strings.Contains(body, "{{define \"must\"}}") ||
				!strings.Contains(body, "Recipe text.") {
				t.Errorf("rendered body = %q, want a recipe and no must section", body)
			}
		})
	}
}

func TestBuild_TableKeepsItsBlankLine(t *testing.T) {
	t.Parallel()

	const baseBody = "## Clauses\n\n### levels\n\nPick one level:\n\n| Level | Path |\n|---|---|\n" +
		"| Atoms | `atoms/` |\n\nThen stop.\n"
	const langBody = "# Demo\n\n> Summary.\n\n## When\n\n- Always.\n\n## Clauses\n\n### levels\n"

	base, err := ParseBase("base.md", Source{
		Meta: []byte("family: demo\nlanguages: [go]\n"), Body: baseBody, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	lang, err := ParseLang("go/demo.md", Source{
		Meta: []byte("id: demo\ntarget: rules/demo.md\n"), Body: langBody, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseLang: %v", err)
	}
	fam, err := Build(base, []LangFile{{Lang: "go", Doc: lang}})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	want := "1. Pick one level:\n\n   | Level | Path |\n   |---|---|\n   | Atoms | `atoms/` |\n" +
		"   Then stop.\n"
	if body := fam.Members[0].Rendered.Body; !strings.Contains(body, want) {
		t.Errorf("body = %q, want it to contain %q", body, want)
	}
}
