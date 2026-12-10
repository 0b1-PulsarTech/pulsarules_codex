package family

import (
	"slices"
	"strings"
	"testing"
)

const verbatimBase = `## Applies to

For {{.subject}}.

## Clauses

### first

Return a pair.

- Forbidden: Raising.

## Recipe

Generic recipe line.

### Sub heading

Nested line.

## Catalog

| a | b |

## Outputs

- An output.

## Approved

- An approved use.

## Rejected

- A rejected use.
`

const verbatimLang = "# Demo\n\n> Summary.\n\n## Words\n\n- subject: Go\n\n" +
	"## Applies to\n\n## When\n\n- Always.\n\n## Clauses\n\n### first\n"

func verbatimFamily(t *testing.T, body string, recipe *Document) (Family, error) {
	t.Helper()

	base, err := ParseBase("base.md", Source{
		Meta: []byte("family: demo\nlanguages: [go]\n"), Body: body, FirstLine: 1,
	})
	if err != nil {
		return Family{}, err
	}
	lang, err := ParseLang("go/demo.md", Source{
		Meta: []byte("id: demo\ntarget: patterns/demo.md\n"), Body: verbatimLang, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseLang: %v", err)
	}
	return Build(base, []LangFile{{Lang: "go", Doc: lang, Recipe: recipe}})
}

func TestParseLang_TargetRoot(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		target  string
		wantErr bool
	}{
		{name: "rules", target: "rules/a/x.md"},
		{name: "patterns", target: "patterns/a/x.md"},
		{name: "workflows", target: "workflows/x.md", wantErr: true},
		{name: "not markdown", target: "patterns/x.txt", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseLang("go/x.md", Source{
				Meta: []byte("id: x\ntarget: " + testCase.target + "\n"),
				Body: verbatimLang, FirstLine: 1,
			})
			if gotErr := err != nil; gotErr != testCase.wantErr {
				t.Errorf("ParseLang error = %v, wantErr %v", err, testCase.wantErr)
			}
		})
	}
}

func TestBuild_Verbatim(t *testing.T) {
	t.Parallel()

	recipe := &Document{Path: "go/demo.recipe.md", Text: "Language recipe for {{.subject}}.\n"}
	fam, err := verbatimFamily(t, verbatimBase, recipe)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	body := fam.Members[0].Rendered.Body
	for _, want := range []string{
		"{{define \"recipe\"}}\nGeneric recipe line.\n\n### Sub heading\n\nNested line.\n\n" +
			"Language recipe for Go.\n{{end}}\n",
		"{{define \"catalog\"}}\n| a | b |\n{{end}}\n",
		"{{define \"outputs\"}}\n- An output.\n{{end}}\n",
		"{{define \"approved\"}}\n- An approved use.\n{{end}}\n",
		"{{define \"rejected\"}}\n- A rejected use.\n{{end}}\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
	if !fam.Members[0].IsPattern() {
		t.Errorf("member with a patterns/ target is not a pattern")
	}
}

func TestBuild_RecipeAlone(t *testing.T) {
	t.Parallel()

	body := strings.Replace(
		verbatimBase,
		"Generic recipe line.\n\n### Sub heading\n\nNested line.\n",
		"",
		1,
	)
	body = strings.Replace(body, "## Recipe\n\n", "", 1)
	recipe := &Document{Path: "go/demo.recipe.md", Text: "Only the language.\n"}
	fam, err := verbatimFamily(t, body, recipe)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := fam.Members[0].Rendered.Body; !strings.Contains(
		got, "{{define \"recipe\"}}\nOnly the language.\n{{end}}\n",
	) {
		t.Errorf("language recipe alone not rendered:\n%s", got)
	}
}

func TestSubset_OmitsVerbatim(t *testing.T) {
	t.Parallel()

	recipe := &Document{Path: "go/demo.recipe.md", Text: "Language recipe.\n"}
	fam, err := verbatimFamily(t, verbatimBase, recipe)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	rendered, _, err := Subset(fam.Base, fam.Members[0], []string{"first"})
	if err != nil {
		t.Fatalf("Subset: %v", err)
	}
	for _, name := range []string{"recipe", "catalog", "outputs", "approved", "rejected"} {
		if strings.Contains(rendered.Body, `{{define "`+name+`"}}`) {
			t.Errorf("subset kept the %s section:\n%s", name, rendered.Body)
		}
	}
}

func TestParseBase_VerbatimErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want string
	}{
		{"duplicate", verbatimBase + "\n## Recipe\n\nAgain.\n", "duplicate section"},
		{"empty", strings.Replace(verbatimBase, "- An output.\n", "", 1), "is empty"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := verbatimFamily(t, testCase.body, nil)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Errorf("error = %v, want one containing %q", err, testCase.want)
			}
		})
	}
}

func TestBaseFenceLines_Recipe(t *testing.T) {
	t.Parallel()

	fence := "```go\nx := 1\n```\n"
	testCases := []struct {
		name string
		body string
		want []int
	}{
		{"generic recipe", "## Recipe\n\n" + fence, []int{9}},
		{"catalog keeps its fence", "## Catalog\n\n" + fence, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body := "## Clauses\n\n### one\n\nText.\n\n" + testCase.body
			base, err := ParseBase("base.md", Source{
				Meta: []byte("family: demo\nlanguages: [go]\n"), Body: body, FirstLine: 1,
			})
			if err != nil {
				t.Fatalf("ParseBase: %v", err)
			}
			if got := base.FenceLines(); !slices.Equal(got, testCase.want) {
				t.Errorf("FenceLines = %v, want %v", got, testCase.want)
			}
		})
	}
}
