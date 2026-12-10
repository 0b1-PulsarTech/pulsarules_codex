package family

import (
	"strings"
	"testing"
)

func TestParseLangConcept(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		body     string
		wantKind Kind
		wantErr  string
	}{
		{"empty", "", KindBase, ""},
		{"fact", "Fact: a fact.\n", KindFact, ""},
		{"fact continues", "Fact: a fact\nthat goes on.\n", KindFact, ""},
		{"override and why", "Override: new text.\nWhy: because.\n", KindOverride, ""},
		{"override without why", "Override: new text.\n", KindOverride, "needs a Why"},
		{"why without override", "Fact: x\nWhy: y\n", KindFact, "Why without Override"},
		{"not applicable", "N/A: no `x` here.\n", KindNA, ""},
		{"see", "See: [[rule#concept]] clause 2\n", KindSee, ""},
		{"fact and na", "Fact: x\nN/A: y\n", KindFact, "more than one"},
		{"unknown label", "Facts: x\n", KindBase, `unknown label "Facts"`},
		{"bare text", "just prose\n", KindBase, "text without a label"},
		{"forbidden alone", "Forbidden: a bad thing.\n", KindBase, ""},
		{"check with fact", "Fact: x\nCheck: y\n", KindFact, ""},
		{"bullet label", "- Fact: x\n", KindFact, ""},
		{"empty label", "Fact:\n", KindFact, "empty"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			secs := []section{{level: 3, title: "demo", line: 4, body: linesOf(testCase.body, 5)}}
			concepts, err := conceptsOf("file.md", secs, roleLang)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if concepts[0].Kind != testCase.wantKind {
				t.Errorf("kind = %v, want %v", concepts[0].Kind, testCase.wantKind)
			}
		})
	}
}

func TestParseBaseConcept(t *testing.T) {
	t.Parallel()

	body := "## Clauses\n\n### one\n\nText a.\nText b.\n\n- Forbidden: bad.\n- Check: good.\n"
	base, err := ParseBase("base.md", Source{
		Meta: []byte("family: f\nlanguages: [go]\n"), Body: body, FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	got := base.Clauses[0]
	if len(got.Text) != 2 || len(got.Forbidden) != 1 || len(got.Check) != 1 {
		t.Errorf("concept = %+v, want 2 text, 1 forbidden, 1 check", got)
	}
	if got.Line != 3 || got.Text[0].line != 5 {
		t.Errorf("lines = %d and %d, want 3 and 5", got.Line, got.Text[0].line)
	}
}

func linesOf(text string, first int) []sourceLine {
	var out []sourceLine
	for idx, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if text != "" {
			out = append(out, sourceLine{text: line, line: first + idx})
		}
	}
	return out
}

func TestParseBaseConcept_ProseLabel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		body    string
		wantErr string
		want    int
	}{
		{"prose with a word and a colon", "Lifetime: singleton or factory.\nMore text.\n", "", 2},
		{"bullet with an unknown label stays prose", "Text.\n- Facts: x\n", "", 2},
		{"known label after prose", "Lifetime: x.\n- Check: y\n", "", 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			secs := []section{{level: 3, title: "demo", line: 4, body: linesOf(testCase.body, 5)}}
			concepts, err := conceptsOf("base.md", secs, roleBase)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got := len(concepts[0].Text) + len(concepts[0].Check); got != testCase.want {
				t.Errorf("text+check lines = %d, want %d", got, testCase.want)
			}
		})
	}
}
