package trigger

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type fakeFacts struct {
	languages map[language.ID]bool
	commands  map[string]string
	servers   map[string]bool
	skills    map[string]bool
}

func (facts fakeFacts) HasLanguage(id language.ID) bool { return facts.languages[id] }

func (facts fakeFacts) MCPName(command string) (string, bool) {
	name, ok := facts.commands[command]
	return name, ok
}

func (facts fakeFacts) HasMCP(name string) bool { return facts.servers[name] }

func (facts fakeFacts) SkillInstalled(id string) bool { return facts.skills[id] }

func (facts fakeFacts) Hooks() hookcfg.Entry { return hookcfg.Entry{} }

func TestRequires_EnvironmentAndFacts(t *testing.T) {
	t.Parallel()

	facts := fakeFacts{
		languages: map[language.ID]bool{language.Go: true},
		commands:  map[string]string{"gopls": "gopls"},
		servers:   map[string]bool{"tracker": true},
		skills:    map[string]bool{"gopls-navigation": true},
	}
	const dir = "/work/acme"
	testCases := []struct {
		name     string
		requires Requires
		env      Env
		want     bool
	}{
		{"nothing required", Requires{}, Env{}, true},
		{"project dir present", Requires{ProjectDir: true}, Env{ProjectDir: dir}, true},
		{"project dir absent", Requires{ProjectDir: true}, Env{}, false},
		{"missing project dir wanted", Requires{NoProjectDir: true}, Env{}, true},
		{
			"missing project dir but one exists",
			Requires{NoProjectDir: true},
			Env{ProjectDir: dir},
			false,
		},
		{"language held", Requires{Language: language.Go}, Env{}, true},
		{"language not held", Requires{Language: language.Dart}, Env{}, false},
		{"mcp command configured", Requires{MCPCommand: "gopls"}, Env{}, true},
		{"mcp command not configured", Requires{MCPCommand: "dart"}, Env{}, false},
		{"mcp name configured", Requires{MCPName: "tracker"}, Env{}, true},
		{"mcp name not configured", Requires{MCPName: "other"}, Env{}, false},
		{"skill installed", Requires{Skill: "gopls-navigation"}, Env{}, true},
		{"skill missing", Requires{Skill: "go-style"}, Env{}, false},
		{"other dialect passes", Requires{NotDialect: "codex"}, Env{Dialect: "claude"}, true},
		{"excluded dialect fails", Requires{NotDialect: "codex"}, Env{Dialect: "codex"}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			engine := Engine[fakePayload]{
				Facts:   facts,
				Markers: newFakeMarkers(),
				Env:     testCase.env,
			}
			if got := engine.satisfied(testCase.requires); got != testCase.want {
				t.Errorf("satisfied(%+v) = %v, want %v", testCase.requires, got, testCase.want)
			}
		})
	}
}

func TestRequires_Markers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		requires Requires
		turn     string
		session  string
		want     bool
	}{
		{"turn marker present", Requires{TurnHas: "edited"}, "edited", "", true},
		{"turn marker absent", Requires{TurnHas: "edited"}, "", "", false},
		{"turn marker forbidden but set", Requires{TurnLacks: "done"}, "done", "", false},
		{"turn marker forbidden and clear", Requires{TurnLacks: "done"}, "", "", true},
		{"session marker forbidden but set", Requires{SessionLacks: "router"}, "", "router", false},
		{"session marker forbidden and clear", Requires{SessionLacks: "router"}, "", "", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			markers := newFakeMarkers()
			markers.MarkTurn(testCase.turn)
			markers.MarkSession(testCase.session)
			engine := Engine[fakePayload]{Markers: markers}
			if got := engine.satisfied(testCase.requires); got != testCase.want {
				t.Errorf("satisfied(%+v) = %v, want %v", testCase.requires, got, testCase.want)
			}
		})
	}
}

func TestRequires_NoFactsFailsClosed(t *testing.T) {
	t.Parallel()

	engine := Engine[fakePayload]{Markers: newFakeMarkers()}
	for _, requires := range []Requires{
		{Language: language.Go}, {MCPCommand: "gopls"}, {MCPName: "tracker"}, {Skill: "go-style"},
	} {
		if engine.satisfied(requires) {
			t.Errorf("satisfied(%+v) = true without facts, want false", requires)
		}
	}
}
