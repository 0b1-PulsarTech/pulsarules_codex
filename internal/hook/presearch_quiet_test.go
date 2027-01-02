package hook

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestPreSearch_Allows(t *testing.T) {
	t.Parallel()

	noMCP := goProject()
	delete(noMCP, ".mcp.json")
	noGo := goProject()
	delete(noGo, "go.mod")
	delete(noGo, "main.go")
	off := steerFixture{files: goProject(), hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
		Mode: hookcfg.ModeOff,
	}}}
	offGo := steerFixture{files: goProject(), hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
		Languages: map[language.ID]hookcfg.LanguageChoice{language.Go: {Mode: hookcfg.ModeOff}},
	}}}
	solo := false
	freeAgents := steerFixture{
		files: goProject(),
		hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
			Subagents: &solo,
		}},
	}
	testCases := []steerCase{
		{
			name: "no MCP configured", fixture: steerFixture{files: noMCP}, tool: "Grep",
			input: `{"pattern":"NewServer","type":"go"}`,
		},
		{
			name: "no Go in the project", fixture: steerFixture{files: noGo}, tool: "Grep",
			input: `{"pattern":"NewServer","type":"go"}`,
		},
		{
			name:    "mode off",
			fixture: off,
			tool:    "Grep",
			input:   `{"pattern":"NewServer","type":"go"}`,
		},
		{
			name:    "go off",
			fixture: offGo,
			tool:    "Grep",
			input:   `{"pattern":"NewServer","type":"go"}`,
		},
		{
			name: "subagents free", fixture: freeAgents, tool: "Grep", agent: "agent-7",
			input: `{"pattern":"NewServer","type":"go"}`,
		},
	}
	runSteerCases(t, testCases)
}

func TestPreSearch_AllowsOrdinarySearches(t *testing.T) {
	t.Parallel()

	claude := steerFixture{files: goProject()}
	testCases := []steerCase{
		{
			name: "plain text", fixture: claude, tool: "Grep",
			input: `{"pattern":"connection refused","type":"go"}`,
		},
		{
			name: "log file", fixture: claude, tool: "Bash",
			input: bashInput("grep -rn NewServer app.log"),
		},
		{
			name: "markdown glob", fixture: claude, tool: "Grep",
			input: `{"pattern":"NewServer","glob":"*.md"}`,
		},
		{
			name: "pipe filter", fixture: claude, tool: "Bash",
			input: bashInput("go test ./... | grep FAIL"),
		},
		{
			name: "outside the project", fixture: claude, tool: "Grep",
			input: `{"pattern":"NewServer","type":"go","path":"/opt/acme/other"}`,
		},
		{
			name: "skip dir", fixture: claude, tool: "Bash",
			input: bashInput("rg NewServer -t go node_modules"),
		},
		{
			name: "plain text grep over the project", fixture: claude, tool: "Bash",
			input: bashInput(`grep -rn "connection refused" .`),
		},
		{
			name:  "a bare search outside every module",
			tool:  "Bash",
			input: bashInput("rg NewServer"),
			fixture: steerFixture{files: map[string]string{
				"server/go.mod":  "module acme\n",
				"server/main.go": "package main\n",
				".mcp.json":      renamedClaudeMCP,
			}},
		},
		{
			name: "exec_command is not a shell name", fixture: claude, tool: "exec_command",
			input: bashInput("rg NewServer -t go"),
		},
		{
			name: "a configured language list replaces detection", tool: "Grep",
			fixture: steerFixture{files: goProject(), languages: []string{"dart"}},
			input:   `{"pattern":"NewServer","type":"go"}`,
		},
		{
			name:    "not a search tool",
			fixture: claude,
			tool:    "Read",
			input:   `{"file_path":"main.go"}`,
		},
	}
	runSteerCases(t, testCases)
}

func TestPreSearch_RetryPassesAnySearchOfTheLanguage(t *testing.T) {
	t.Parallel()

	disp, out := steerFixture{files: goProject()}.dispatcher(t)
	session := uniqueSessionID(t)
	denied := steerPayload(session, "", "Grep", `{"pattern":"NewServer","type":"go"}`)
	other := steerPayload(session, "", "Grep", `{"pattern":"NewClient","type":"go"}`)
	steps := []struct {
		name    string
		payload []byte
		want    string
	}{
		{"first attempt is denied", denied, "deny"},
		{"the identical repeat is denied again", denied, "deny"},
		{"the third attempt is allowed", denied, "none"},
		{"a different search of the language is allowed", other, "none"},
		{"the first search stays allowed", denied, "none"},
	}
	for _, step := range steps {
		out.Reset()
		_ = disp.Dispatch("pre-search", step.payload)
		assertSteer(t, steerCase{name: step.name, want: step.want}, out.String())
	}
}

func TestPreSearch_RetryIsPerAgent(t *testing.T) {
	t.Parallel()

	disp, out := steerFixture{files: goProject()}.dispatcher(t)
	session := uniqueSessionID(t)
	steps := []struct {
		agent string
		want  string
	}{
		{"agent-a", "deny"},
		{"agent-a", "deny"},
		{"agent-a", "none"},
		{"agent-b", "deny"},
		{"agent-b", "deny"},
		{"agent-b", "none"},
	}
	for _, step := range steps {
		out.Reset()
		payload := steerPayload(session, step.agent, "Grep", `{"pattern":"NewServer","type":"go"}`)
		_ = disp.Dispatch("pre-search", payload)
		assertSteer(t, steerCase{name: step.agent, want: step.want}, out.String())
	}
}

func TestPreSearch_NudgeOncePerAgent(t *testing.T) {
	t.Parallel()

	disp, out := steerFixture{files: dartProject()}.dispatcher(t)
	session := uniqueSessionID(t)
	steps := []struct {
		agent string
		input string
		want  string
	}{
		{"agent-a", `{"pattern":"NewWidget","type":"dart"}`, "context"},
		{"agent-a", `{"pattern":"OtherWidget","type":"dart"}`, "none"},
		{"agent-b", `{"pattern":"OtherWidget","type":"dart"}`, "context"},
		{"", `{"pattern":"OtherWidget","type":"dart"}`, "context"},
		{"", `{"pattern":"AnotherWidget","type":"dart"}`, "none"},
	}
	for _, step := range steps {
		out.Reset()
		_ = disp.Dispatch("pre-search", steerPayload(session, step.agent, "Grep", step.input))
		assertSteer(t, steerCase{name: step.agent, want: step.want}, out.String())
	}
}

func TestPreSearch_NudgeFrequencyFollowsTheConfig(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: dartProject(), hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
		Frequency: hookcfg.FrequencyEveryCall,
	}}}
	disp, out := fixture.dispatcher(t)
	session := uniqueSessionID(t)
	for range 2 {
		out.Reset()
		_ = disp.Dispatch(
			"pre-search",
			steerPayload(session, "", "Grep", `{"pattern":"NewWidget","type":"dart"}`),
		)
		assertSteer(t, steerCase{name: "every call", want: "context"}, out.String())
	}
}
