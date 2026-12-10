package matrix

import (
	"os"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"
)

func splitTestFrontmatter(raw []byte) (meta []byte, body string, err error) {
	rest := strings.TrimPrefix(string(raw), "---\n")
	head, tail, _ := strings.Cut(rest, "\n---\n")
	return []byte(head), tail, nil
}

func TestRender_Fixture(t *testing.T) {
	t.Parallel()

	fams, err := family.Read(os.DirFS("../testdata/fixture"), splitTestFrontmatter)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	got := Render(fams)
	want, err := os.ReadFile("../testdata/fixture/golden/matrix.md")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("matrix differs from golden:\n%s", got)
	}
}

func langFile(t *testing.T, lang, clauses string) family.LangFile {
	t.Helper()

	doc, err := family.ParseLang(lang+".md", family.Source{
		Meta:      []byte("id: " + lang + "\ntarget: rules/" + lang + ".md\n"),
		Body:      "# T\n\n> S.\n\n## Words\n\n- s: x\n\n## Clauses\n\n" + clauses,
		FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseLang: %v", err)
	}
	return family.LangFile{Lang: lang, Doc: doc}
}

func TestRender_GoOnly(t *testing.T) {
	t.Parallel()

	const base = "## Applies to\n\nFor {{.s}}.\n\n## Clauses\n\n### only-go\n\nText.\n"
	parsed, err := family.ParseBase("base.md", family.Source{
		Meta: []byte("family: demo\nlanguages: [go, dart]\n"), Body: base, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	fam, err := family.Build(parsed, []family.LangFile{
		langFile(t, "go", "### only-go\n"),
		langFile(t, "dart", "### only-go\n\nN/A: `x` is absent.\n"),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	got := Render([]family.Family{fam})
	if !strings.Contains(got, "| demo | only-go | slot | - | - | Go-only |") {
		t.Errorf("want a Go-only row, got:\n%s", got)
	}
}

func TestSplice(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		doc     string
		want    string
		wantErr bool
	}{
		{
			name: "replaces the region",
			doc:  "a\n" + Begin + "\nold\n" + End + "\nz\n",
			want: "a\n" + Begin + "\nNEW\n" + End + "\nz\n",
		},
		{name: "missing markers", doc: "a\n", wantErr: true},
		{name: "end before begin", doc: End + "\n" + Begin + "\n", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Splice(testCase.doc, "NEW\n")
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRender_SingleLanguageFamilySkipped(t *testing.T) {
	t.Parallel()

	const base = "## Clauses\n\n### alone\n\nText.\n"
	parsed, err := family.ParseBase("base.md", family.Source{
		Meta: []byte("family: solo\nlanguages: [go]\n"), Body: base, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	fam, err := family.Build(parsed, []family.LangFile{langFile(t, "go", "### alone\n")})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := Render([]family.Family{fam}); strings.Contains(got, "solo") {
		t.Errorf("a one-language family has nothing to compare, got:\n%s", got)
	}
}
