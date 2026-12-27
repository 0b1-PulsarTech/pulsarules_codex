package guard

import (
	"os"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type fakeInput struct {
	isReadOnly bool
	tool       string
	input      string
}

func (fakeInput) Agent() string { return "" }

func specFor(settings hookcfg.Guards) Spec[fakeInput] {
	return Spec[fakeInput]{
		Settings:   settings,
		Texts:      templates.New(os.DirFS("../../../knowledge/templates")),
		Tool:       func(in fakeInput) string { return in.tool },
		Input:      func(in fakeInput) []byte { return []byte(in.input) },
		IsReadOnly: func(in fakeInput) bool { return in.isReadOnly },
		PinsModel:  func(agentType string) bool { return agentType == "acme-pinned" },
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

func TestRows_ReadOnlyGit(t *testing.T) {
	t.Parallel()

	const commit, status = `{"command":"git commit -m x"}`, `{"command":"git status"}`
	block := hookcfg.Guards{ReadOnlyGit: hookcfg.ModeDeny}
	testCases := []struct {
		name     string
		settings hookcfg.Guards
		in       fakeInput
		want     bool
	}{
		{name: "off by default", in: fakeInput{tool: "Bash", input: commit, isReadOnly: true}},
		{
			name: "a read-only agent is blocked", settings: block,
			in: fakeInput{tool: "Bash", input: commit, isReadOnly: true}, want: true,
		},
		{
			name: "a writer commits", settings: block,
			in: fakeInput{tool: "Bash", input: commit},
		},
		{
			name: "a read-only agent reads", settings: block,
			in: fakeInput{tool: "Bash", input: status, isReadOnly: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			text, got := fired(t, testCase.settings, testCase.in)["read-only-git"]
			if got != testCase.want || got && !strings.Contains(text, "read-only") {
				t.Errorf("fired = %v (%q), want %v", got, text, testCase.want)
			}
		})
	}
}

func TestRows_Publish(t *testing.T) {
	t.Parallel()

	push := fakeInput{tool: "Bash", input: `{"command":"git push"}`}
	testCases := []struct {
		name     string
		settings hookcfg.Guards
		in       fakeInput
		want     bool
	}{
		{name: "off by default", in: push},
		{
			name: "deny blocks a push", in: push, want: true,
			settings: hookcfg.Guards{Publish: hookcfg.ModeDeny},
		},
		{
			name:     "deny lets a local command run",
			settings: hookcfg.Guards{Publish: hookcfg.ModeDeny},
			in:       fakeInput{tool: "Bash", input: `{"command":"git commit -m x"}`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			text, got := fired(t, testCase.settings, testCase.in)["publish"]
			if got != testCase.want || got && !strings.Contains(text, "hooks.guards.publish") {
				t.Errorf("fired = %v (%q), want %v", got, text, testCase.want)
			}
		})
	}
}

func TestRows_SubagentModel(t *testing.T) {
	t.Parallel()

	block := hookcfg.Guards{SubagentModel: hookcfg.ModeDeny}
	testCases := []struct {
		name     string
		settings hookcfg.Guards
		input    string
		want     bool
	}{
		{name: "off by default", input: `{"subagent_type":"acme-open"}`},
		{
			name: "deny blocks a call with no model", settings: block,
			input: `{"subagent_type":"acme-open"}`, want: true,
		},
		{name: "a model passes", settings: block, input: `{"model":"haiku"}`},
		{name: "a pinned type passes", settings: block, input: `{"subagent_type":"acme-pinned"}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			in := fakeInput{tool: "Agent", input: testCase.input}
			text, got := fired(t, testCase.settings, in)["subagent-model"]
			if got != testCase.want ||
				got && !strings.Contains(text, "hooks.guards.subagent-model") {
				t.Errorf("fired = %v (%q), want %v", got, text, testCase.want)
			}
		})
	}
}
