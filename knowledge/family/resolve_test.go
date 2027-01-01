package family

import "testing"

func TestHasCodeSpan(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"span", "no `x` here", true},
		{"none", "no span here", false},
		{"unclosed", "no `x here", false},
		{"empty span", "no `` here", false},
		{"blank span", "no ` ` here", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := HasCodeSpan(testCase.text); got != testCase.want {
				t.Errorf("HasCodeSpan(%q) = %v, want %v", testCase.text, got, testCase.want)
			}
		})
	}
}

func TestConceptSentence(t *testing.T) {
	t.Parallel()

	concept := Concept{Line: 3, Text: linesOf("first\nsecond\n", 7)}
	if got := concept.Sentence(); got != "first second" {
		t.Errorf("Sentence = %q", got)
	}
	if got := concept.TextLine(); got != 7 {
		t.Errorf("TextLine = %d, want 7", got)
	}
	if got := (&Concept{Line: 3}).TextLine(); got != 3 {
		t.Errorf("empty TextLine = %d, want 3", got)
	}
}
