package family

import (
	"slices"
	"strings"
	"testing"
)

func buildOne(t *testing.T, langBody string, examples *Document) (Family, error) {
	t.Helper()

	const testBase = `## Applies to

For {{.subject}}.

## Clauses

### first

Return {{.shape}}.

- Forbidden: Raising.
- Check: Returns {{.shape}}.

### second

Second text.

### third

Third text.
`

	base, err := ParseBase("base.md", Source{
		Meta: []byte("family: demo\nlanguages: [go]\n"), Body: testBase, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	lang, err := ParseLang("go/demo.md", Source{
		Meta: []byte("id: demo\ntarget: rules/demo.md\n"), Body: langBody, FirstLine: 1,
	})
	if err != nil {
		return Family{}, err
	}
	return Build(base, []LangFile{{Lang: "go", Doc: lang, Examples: examples}})
}

const testLangHead = "# Demo\n\n> Summary.\n\n## Words\n\n- subject: Go\n- shape: a pair\n\n" +
	"## Applies to\n\n## When\n\n- Always.\n\n## Clauses\n\n"

func TestBuild_Numbering(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		clauses string
		want    []string
	}{
		{
			"all base", "### first\n\n### second\n\n### third\n",
			[]string{"1. Return a pair.", "2. Second text.", "3. Third text."},
		},
		{
			"na and see skip a number",
			"### first\n\n### second\n\nN/A: no `x` here.\n\n### third\n\nSee: [[other#third]] clause 1\n",
			[]string{"1. Return a pair."},
		},
		{
			"fact and override",
			"### first\n\nFact: A fact.\n\n### second\n\nOverride: New second.\nWhy: reason.\n\n### third\n",
			[]string{"1. Return a pair.\n   A fact.", "2. New second.", "3. Third text."},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fam, err := buildOne(t, testLangHead+testCase.clauses, nil)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			body := fam.Members[0].Rendered.Body
			for _, want := range testCase.want {
				if !strings.Contains(body, want+"\n") {
					t.Errorf("body missing %q:\n%s", want, body)
				}
			}
			if strings.Contains(body, "4. ") {
				t.Errorf("body has a stray fourth clause:\n%s", body)
			}
		})
	}
}

func TestBuild_Sections(t *testing.T) {
	t.Parallel()

	clauses := "### first\n\nForbidden: Extra bad.\n\n### second\n\nN/A: no `y`.\n\n### third\n"
	fam, err := buildOne(
		t,
		testLangHead+clauses,
		&Document{Path: "ex.md", Text: "{{clauses \"first\" \"third\"}}.\n"},
	)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	body := fam.Members[0].Rendered.Body
	for _, want := range []string{
		"# Demo\n\n> Summary.\n\nFor Go.\n",
		"{{define \"when\"}}\n- Always.\n{{end}}",
		"{{define \"examples\"}}\nClauses 1 and 2.\n{{end}}",
		"{{define \"forbidden\"}}\n- Raising.\n- Extra bad.\n{{end}}",
		"{{define \"validation\"}}\n- [ ] Returns a pair.\n{{end}}",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}

func TestBuild_Failures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		clauses string
		words   string
		want    string
	}{
		{"missing concept", "### first\n\n### second\n", "", `concept "third" missing`},
		{
			"unknown concept",
			"### first\n\n### second\n\n### third\n\n### fourth\n",
			"",
			`unknown concept "fourth"`,
		},
		{
			"duplicate heading",
			"### first\n\n### first\n\n### second\n\n### third\n",
			"",
			`duplicate concept "first"`,
		},
		{"missing word", "### first\n\n### second\n\n### third\n", "- shape: x\n", "subject"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			head := testLangHead
			if testCase.words != "" {
				head = strings.Replace(head, "- subject: Go\n- shape: a pair\n", testCase.words, 1)
			}
			_, err := buildOne(t, head+testCase.clauses, nil)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("err = %v, want containing %q", err, testCase.want)
			}
		})
	}
}

func TestBuild_Escape(t *testing.T) {
	t.Parallel()

	clauses := "### first\n\nFact: Write {{\"{{\"}}x}}.\n\n### second\n\n### third\n"
	fam, err := buildOne(t, testLangHead+clauses, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if want := "   Write {{\"{{\"}}x}}.\n"; !strings.Contains(fam.Members[0].Rendered.Body, want) {
		t.Errorf("body missing re-escaped %q:\n%s", want, fam.Members[0].Rendered.Body)
	}
}

func TestBuild_Origins(t *testing.T) {
	t.Parallel()

	fam, err := buildOne(t, testLangHead+"### first\n\n### second\n\n### third\n", nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	rendered := fam.Members[0].Rendered
	lines := strings.Split(strings.TrimSuffix(rendered.Body, "\n"), "\n")
	for idx, line := range lines {
		if strings.HasPrefix(line, "1. Return") {
			if got := rendered.Origins[idx]; got.Path != "base.md" || got.Line != 9 {
				t.Errorf("origin of %q = %+v, want base.md:9", line, got)
			}
		}
	}
	if len(rendered.Origins) != len(lines) {
		t.Errorf("origins = %d, lines = %d", len(rendered.Origins), len(lines))
	}
}

func TestSubset(t *testing.T) {
	t.Parallel()

	fam, err := buildOne(t, testLangHead+"### first\n\n### second\n\n### third\n", nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	member := fam.Members[0]
	testCases := []struct {
		name      string
		names     []string
		wantIDs   []string
		wantIn    []string
		wantNotIn []string
		wantErr   bool
	}{
		{
			name: "keeps base order and renumbers", names: []string{"third", "first"},
			wantIDs:   []string{"first", "third"},
			wantIn:    []string{"1. Return a pair.", "2. Third text.", "Raising."},
			wantNotIn: []string{"Second text."},
		},
		{
			name: "drops the forbidden line of a skipped clause", names: []string{"second"},
			wantIDs: []string{"second"}, wantIn: []string{"1. Second text."},
			wantNotIn: []string{"Raising.", "Returns a pair."},
		},
		{name: "unknown clause", names: []string{"nope"}, wantErr: true},
		{name: "no clause", names: nil, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ids, subErr := Subset(fam.Base, member, testCase.names)
			if (subErr != nil) != testCase.wantErr {
				t.Fatalf("Subset error = %v, wantErr %v", subErr, testCase.wantErr)
			}
			if testCase.wantErr {
				return
			}
			if !slices.Equal(ids, testCase.wantIDs) {
				t.Errorf("ids = %v, want %v", ids, testCase.wantIDs)
			}
			for _, want := range testCase.wantIn {
				if !strings.Contains(got.Body, want) {
					t.Errorf("body lacks %q:\n%s", want, got.Body)
				}
			}
			for _, bad := range testCase.wantNotIn {
				if strings.Contains(got.Body, bad) {
					t.Errorf("body holds %q:\n%s", bad, got.Body)
				}
			}
		})
	}
}

func TestEmitterExpand_EmojiAnchors(t *testing.T) {
	t.Parallel()

	em := newEmitter(nil, nil)
	line := located{path: "base.md", line: sourceLine{text: "Areas: {{ emojiAnchors }}.", line: 1}}
	if err := em.expand(line, ""); err != nil {
		t.Fatalf("expand: %v", err)
	}
	if got := em.lines[0]; !strings.HasPrefix(got, "Areas: lead (`:seedling:`") {
		t.Errorf("expanded line = %q, want the emoji anchors filled in", got)
	}
}
