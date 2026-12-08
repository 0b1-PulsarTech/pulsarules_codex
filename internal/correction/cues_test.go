package correction

import "testing"

func TestIsCorrection(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"leading no with comma", "No, use the helper instead", true},
		{"dont", "Don't add a comment there", true},
		{"never", "never write to /tmp", true},
		{"stop", "please stop doing that", true},
		{"wrong", "that is wrong", true},
		{"not like that", "not like that, split the file", true},
		{"told you", "I told you to run the gate", true},
		{"portuguese nao", "nao faca isso", true},
		{"portuguese accent", "Não, use o helper", true},
		{"nunca", "nunca use sed", true},
		{"pare", "pare de commitar", true},
		{"errado", "isso esta errado", true},
		{"de novo", "de novo o mesmo erro", true},
		{"ja falei", "já falei para rodar o gate", true},
		{"plain request", "please add a flag for the format", false},
		{"no as preposition", "no arquivo principal adicione o campo", false},
		{"word containing a cue", "the nonstop runner is fine", false},
		{"long pasted brief", "never " + longFiller(), false},
		{"empty", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsCorrection(testCase.text); got != testCase.want {
				t.Fatalf("IsCorrection(%q) = %v, want %v", testCase.text, got, testCase.want)
			}
		})
	}
}

func longFiller() string {
	filler := make([]byte, 0, 700)
	for len(filler) < 700 {
		filler = append(filler, "word "...)
	}
	return string(filler)
}
