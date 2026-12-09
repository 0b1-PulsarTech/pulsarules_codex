package skillgate

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

type toolCall struct{ call Call }

func (in toolCall) Agent() string { return in.call.AgentID }

func rowByID(t *testing.T, rows []trigger.Row[toolCall], id string) trigger.Row[toolCall] {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("no row %q", id)
	return trigger.Row[toolCall]{}
}

type rowStep struct {
	row       string
	call      Call
	wantText  string
	wantBlock bool
}

func TestRows(t *testing.T) {
	t.Parallel()

	testWrite := Call{
		Session:    "s1",
		Tool:       "Write",
		ProjectDir: "/repo",
		FilePath:   "/repo/a_test.go",
	}
	loadSkill := Call{Session: "s1", Tool: "Skill", Skill: "acme-plugin:integration-tests"}
	commit := bashCall("git commit -m x")
	testCases := []struct {
		name  string
		mode  hookcfg.Mode
		off   bool
		steps []rowStep
	}{
		{name: "deny until the skill is loaded", steps: []rowStep{
			{row: GateEditID, call: testWrite, wantText: "integration-tests", wantBlock: true},
			{row: GateEditID, call: testWrite, wantText: "integration-tests", wantBlock: true},
			{row: LoadedID, call: loadSkill},
			{row: GateEditID, call: testWrite},
		}},
		{name: "a git commit needs commits", steps: []rowStep{
			{row: GateBashID, call: commit, wantText: "commits", wantBlock: true},
		}},
		{name: "warn says it once", mode: hookcfg.ModeWarn, steps: []rowStep{
			{row: GateEditID, call: testWrite, wantText: "integration-tests"},
			{row: GateEditID, call: testWrite},
		}},
		{name: "a host without the gate", off: true, steps: []rowStep{
			{row: GateEditID, call: testWrite},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gate := embeddedGate(t)
			gate.Config.Mode = testCase.mode
			rows := Rows(Spec[toolCall]{
				Gate: gate, Off: testCase.off,
				Call: func(in toolCall) Call { return in.call },
			})
			for idx, step := range testCase.steps {
				row := rowByID(t, rows, step.row)
				if row.Match != nil && !row.Match(toolCall{step.call}) {
					t.Fatalf("step %d: row %s does not match %+v", idx, step.row, step.call)
				}
				got, err := row.Produce(toolCall{step.call})
				if err != nil {
					t.Fatalf("step %d: Produce() error = %v", idx, err)
				}
				if got.Block != step.wantBlock || (step.wantText == "") != (got.Text == "") ||
					!strings.Contains(got.Text, step.wantText) {
					t.Fatalf("step %d: emission = %+v, want block %v naming %q",
						idx, got, step.wantBlock, step.wantText)
				}
			}
		})
	}
}

func TestRows_MatchTools(t *testing.T) {
	t.Parallel()

	rows := Rows(Spec[toolCall]{Call: func(in toolCall) Call { return in.call }})
	testCases := []struct {
		row  string
		tool string
		want bool
	}{
		{GateEditID, "Edit", true},
		{GateEditID, "MultiEdit", true},
		{GateEditID, "Write", true},
		{GateEditID, "Bash", false},
		{GateBashID, "Bash", true},
		{GateBashID, "Grep", false},
		{LoadedID, "Skill", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.row+" "+testCase.tool, func(t *testing.T) {
			t.Parallel()
			row := rowByID(t, rows, testCase.row)
			if got := row.Match(toolCall{Call{Tool: testCase.tool}}); got != testCase.want {
				t.Fatalf("Match(%s) = %v, want %v", testCase.tool, got, testCase.want)
			}
		})
	}
}
