package guard

import (
	"os"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type fakeInput struct {
	tool  string
	input string
}

func (fakeInput) Agent() string { return "" }

func specFor(settings hookcfg.Guards) Spec[fakeInput] {
	return Spec[fakeInput]{
		Settings: settings,
		Texts:    templates.New(os.DirFS("../../../knowledge/templates")),
		Tool:     func(in fakeInput) string { return in.tool },
		Input:    func(in fakeInput) []byte { return []byte(in.input) },
	}
}

func fired(t *testing.T, settings hookcfg.Guards, in fakeInput) map[string]string {
	t.Helper()
	texts := map[string]string{}
	for _, row := range Rows(specFor(settings)) {
		if !row.Match(in) {
			continue
		}
		emission, err := row.Produce(in)
		if err != nil {
			t.Fatalf("Produce(%s): %v", row.ID, err)
		}
		texts[row.ID] = emission.Text
	}
	return texts
}

func TestRows_EnvRead(t *testing.T) {
	t.Parallel()

	read := fakeInput{tool: "Read", input: `{"file_path":"/acme/.env"}`}
	testCases := []struct {
		name     string
		settings hookcfg.Guards
		in       fakeInput
		want     bool
	}{
		{name: "blocks by default", in: read, want: true},
		{name: "off lets it through", settings: hookcfg.Guards{EnvRead: hookcfg.ModeOff}, in: read},
		{name: "a malformed input is ignored", in: fakeInput{tool: "Read", input: `{`}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			text, got := fired(t, testCase.settings, testCase.in)["env-read"]
			if got != testCase.want || got && !strings.Contains(text, "hooks.guards.env-read") {
				t.Errorf("fired = %v (%q), want %v", got, text, testCase.want)
			}
		})
	}
}
