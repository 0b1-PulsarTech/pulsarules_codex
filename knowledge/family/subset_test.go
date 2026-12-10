package family

import (
	"strings"
	"testing"
)

func subsetBase() string {
	return `## Applies to

For {{.subject}}.

## Clauses

### first

First text.

- Forbidden: First bad.
- Check: First good.

### second

Second text.

- Forbidden: Second bad.
- Check: Second good.

### third

Third text.

- Forbidden: Third bad.
`
}

func subsetSample() string {
	return "{{clauses \"first\" \"third\"}} - shared sample.\n\nBad: x\n\n" +
		"{{clauses \"second\"}} - second sample.\n\nBad: y\n"
}

func subsetFamily(t *testing.T) Family {
	t.Helper()

	parsed, err := ParseBase("base.md", Source{
		Meta: []byte("family: demo\nlanguages: [go]\n"), Body: subsetBase(), FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	lang, err := ParseLang("go/demo.md", Source{
		Meta: []byte("id: demo\ntarget: rules/demo.md\n"),
		Body: testLangHead + "### first\n\n### second\n\n### third\n", FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseLang: %v", err)
	}
	fam, err := Build(parsed, []LangFile{{
		Lang: "go", Doc: lang, Examples: &Document{Path: "demo.examples.md", Text: subsetSample()},
	}})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return fam
}

func TestSubset_CarriesOwnForbiddenCheckAndExamples(t *testing.T) {
	t.Parallel()

	fam := subsetFamily(t)
	testCases := []struct {
		name      string
		names     []string
		wantIn    []string
		wantNotIn []string
	}{
		{
			name: "second", names: []string{"second"},
			wantIn: []string{
				"- Second bad.", "- [ ] Second good.", "Clause 1 - second sample.", "Bad: y",
			},
			wantNotIn: []string{"First", "Third", "shared sample", "Bad: x"},
		},
		{
			name: "first and third", names: []string{"first", "third"},
			wantIn: []string{
				"- First bad.", "- Third bad.", "- [ ] First good.",
				"Clauses 1 and 2 - shared sample.",
			},
			wantNotIn: []string{"Second", "second sample"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, _, subErr := Subset(fam.Base, fam.Members[0], testCase.names)
			if subErr != nil {
				t.Fatalf("Subset: %v", subErr)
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

func TestSubset_DropsExamplesOfOtherClauses(t *testing.T) {
	t.Parallel()

	doc := &Document{Path: "x.md", Text: "{{clauses \"a\"}} - one.\n\n{{clauses \"b\"}} - two.\n"}
	if got := subsetExamples(doc, []string{"c"}); got != nil {
		t.Errorf("subsetExamples = %+v, want nil", got)
	}
	plain := &Document{Path: "x.md", Text: "No header here.\n"}
	if got := subsetExamples(plain, []string{"c"}); got != plain {
		t.Errorf("a file with no header changed: %+v", got)
	}
}
