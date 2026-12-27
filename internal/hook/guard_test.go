package hook

import (
	"fmt"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

func TestGuards_Rows(t *testing.T) {
	t.Parallel()

	runWholeReadCases(t, []steerCase{
		{
			name: "a .env read is denied by default", tool: "Read", want: "deny",
			input: readInput("/acme/.env", ""), contains: []string{"hooks.guards.env-read"},
		},
		{
			name: "a printed .env is denied", tool: "Bash", want: "deny",
			input: bashInput("cat .env"), contains: []string{"cut -d= -f1 .env"},
		},
		{
			name:  "env-read off is silent",
			tool:  "Bash",
			want:  "none",
			input: bashInput("cat .env"),
			fixture: steerFixture{hooks: hookcfg.Entry{
				Guards: hookcfg.Guards{EnvRead: hookcfg.ModeOff},
			}},
		},
	})
}

func TestGuards_ReadOnlyGit(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{
		files: map[string]string{
			".claude/agents/acme-reader.md": "---\nname: acme-reader\ndisallowedTools: Edit\n---\nRead.\n",
			".claude/agents/acme-writer.md": "---\nname: acme-writer\n---\nWrite.\n",
		},
		hooks: hookcfg.Entry{Guards: hookcfg.Guards{ReadOnlyGit: hookcfg.ModeDeny}},
	}
	testCases := []struct {
		agentType string
		want      string
	}{
		{"acme-reader", "deny"},
		{"acme-writer", "none"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.agentType, func(t *testing.T) {
			t.Parallel()
			disp, out := fixture.dispatcher(t)
			_ = disp.Dispatch("pre-search", fmt.Appendf(
				nil,
				`{"session_id":%q,"agent_id":"a1","agent_type":%q,"tool_name":"Bash","tool_input":%s}`,
				uniqueSessionID(t),
				testCase.agentType,
				bashInput("git commit -m x"),
			))
			assertSteer(t, steerCase{want: testCase.want}, out.String())
		})
	}
}

func TestGuards_SubagentModel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		guards hookcfg.Guards
		want   string
	}{
		{"off by default", hookcfg.Guards{}, "none"},
		{"deny blocks the call", hookcfg.Guards{SubagentModel: hookcfg.ModeDeny}, "deny"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out := steerFixture{hooks: hookcfg.Entry{Guards: testCase.guards}}.dispatcher(t)
			_ = disp.Dispatch("tool-calls",
				steerPayload(uniqueSessionID(t), "", "Agent", `{"subagent_type":"acme-open"}`))
			assertSteer(t, steerCase{want: testCase.want}, out.String())
		})
	}
}
