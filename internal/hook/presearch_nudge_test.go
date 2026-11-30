package hook

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func twoLanguageProject() map[string]string {
	return map[string]string{
		"go.mod":                    "module acme\n\ngo 1.22\n",
		"main.go":                   "package main\n",
		"dart_app/pubspec.yaml":     "name: app\n",
		"dart_app/lib/main.dart":    "void main() {}\n",
		".mcp.json":                 renamedClaudeMCP,
		"dart_app/lib/widget.dart":  "class Widget {}\n",
		"dart_app/test/widget.dart": "void main() {}\n",
	}
}

func TestPreSearch_NudgeIsPerLanguage(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: twoLanguageProject(), hooks: hookcfg.Entry{
		PreSearch: hookcfg.PreSearch{Mode: hookcfg.ModeNudge},
	}}
	disp, out := fixture.dispatcher(t)
	session := uniqueSessionID(t)
	steps := []struct {
		name  string
		input string
		want  string
	}{
		{"a Go nudge", `{"pattern":"NewServer","type":"go"}`, "context"},
		{"a Dart nudge in the same session", `{"pattern":"NewWidget","type":"dart"}`, "context"},
		{"the Go nudge stays once", `{"pattern":"OtherServer","type":"go"}`, "none"},
		{"the Dart nudge stays once", `{"pattern":"OtherWidget","type":"dart"}`, "none"},
	}
	for _, step := range steps {
		out.Reset()
		_ = disp.Dispatch("pre-search", steerPayload(session, "", "Grep", step.input))
		assertSteer(t, steerCase{name: step.name, want: step.want}, out.String())
	}
}

func TestPreSearch_NearestModuleNudges(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: twoLanguageProject()}
	testCases := []steerCase{
		{
			name: "a bare search under the nested Dart package nudges for Dart", fixture: fixture,
			tool: "Bash", input: bashInput("rg Widget dart_app/lib"), want: "context",
			contains: []string{"mcp__sdk__lsp"}, lacks: []string{"mcp__nav__"},
		},
		{
			name: "a bare search at the root nudges for Go", fixture: fixture,
			tool: "Bash", input: bashInput("rg NewServer internal"), want: "context",
			contains: []string{"mcp__nav__go_search"},
		},
		{
			name: "a named language is still the only deny", fixture: fixture,
			tool: "Bash", input: bashInput("rg NewServer -t go dart_app/lib"), want: "deny",
			contains: []string{"mcp__nav__go_search"},
		},
	}
	runSteerCases(t, testCases)
}

func TestPreSearch_ModeConfigStillPicksTheLanguage(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: twoLanguageProject(), hooks: hookcfg.Entry{
		PreSearch: hookcfg.PreSearch{Languages: map[language.ID]hookcfg.LanguageChoice{
			language.Dart: {Mode: hookcfg.ModeOff},
		}},
	}}
	runSteerCases(t, []steerCase{{
		name: "a switched-off language stays silent", fixture: fixture, tool: "Bash",
		input: bashInput("rg Widget dart_app/lib"), want: "none",
	}})
}
