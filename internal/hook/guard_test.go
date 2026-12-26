package hook

import (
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
