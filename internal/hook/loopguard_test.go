package hook

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func failurePayload(session, agent, command, failure string, isInterrupt bool) []byte {
	return fmt.Appendf(
		nil,
		`{"session_id":%q,"agent_id":%q,"tool_name":"Bash","tool_input":%s,"error":%q,"is_interrupt":%t}`,
		session,
		agent,
		bashInput(command),
		failure,
		isInterrupt,
	)
}

func rawFailurePayload(session, agent, tool, input, failure string) []byte {
	return fmt.Appendf(
		nil,
		`{"session_id":%q,"agent_id":%q,"tool_name":%q,"tool_input":%s,"error":%q}`,
		session, agent, tool, input, failure,
	)
}

func TestLoopGuard_ThirdFailureNotesOnce(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	disp, out := steerFixture{}.dispatcher(t)
	session := uniqueSessionID(t)
	t.Cleanup(
		func() { _ = os.Remove(eventlog.Log{Dir: disp.skillGate().Store.Dir}.Path(session, "")) },
	)
	want := []string{"none", "none", "context", "none", "none"}
	for idx, verdict := range want {
		out.Reset()
		_ = disp.Dispatch(
			"loop-guard",
			failurePayload(session, "", "go test ./...", "Exit code 1\nFAIL", false),
		)
		step := steerCase{name: fmt.Sprintf("failure %d", idx+1), want: verdict}
		if verdict == "context" {
			step.contains = []string{"Bash: go test ./...", "failed 3 times"}
		}
		assertSteer(t, step, out.String())
	}
	sum := eventlog.Summarize(eventlog.Log{Dir: disp.skillGate().Store.Dir}.Logs(session))
	if sum.LoopNotes != 1 || sum.LoopSilent != 2 {
		t.Fatalf("summary = %+v, want 1 note and 2 silent", sum)
	}
}

func TestLoopGuard_UnnamedInputsAreFingerprinted(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	testCases := []struct {
		name   string
		inputs []string
		want   string
	}{
		{
			name:   "different mcp inputs",
			inputs: []string{`{"query":"a"}`, `{"query":"b"}`, `{"query":"c"}`},
			want:   "none",
		},
		{
			name:   "same mcp input in another key order",
			inputs: []string{`{"x":1,"y":2}`, `{"y":2,"x":1}`, `{"x":1,"y":2}`},
			want:   "context",
		},
	}
	for _, testCase := range testCases {
		disp, out := steerFixture{}.dispatcher(t)
		session := uniqueSessionID(t) + "-" + strings.ReplaceAll(testCase.name, " ", "_")
		var last string
		for _, input := range testCase.inputs {
			out.Reset()
			_ = disp.Dispatch("loop-guard",
				rawFailurePayload(session, "", "mcp__acme__search", input, "boom"))
			last = out.String()
		}
		assertSteer(t, steerCase{name: testCase.name, want: testCase.want}, last)
	}
}

func TestLoopGuard_SecondAgentLoopIsNoted(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	disp, out := steerFixture{}.dispatcher(t)
	session := uniqueSessionID(t)
	for _, agent := range []string{"agent-a", "agent-b"} {
		for range 3 {
			out.Reset()
			_ = disp.Dispatch("loop-guard",
				failurePayload(session, agent, "go test ./...", "Exit code 1\nFAIL", false))
		}
		assertSteer(t, steerCase{name: agent, want: "context"}, out.String())
	}
}

func TestLoopGuard_IgnoredFailures(t *testing.T) {
	t.Parallel()

	off := steerFixture{hooks: hookcfg.Entry{LoopGuard: hookcfg.LoopGuard{Mode: hookcfg.ModeOff}}}
	testCases := []struct {
		name        string
		fixture     steerFixture
		failure     string
		isInterrupt bool
	}{
		{name: "off is silent", fixture: off, failure: "Exit code 1"},
		{name: "an interrupt is not counted", failure: "Exit code 1", isInterrupt: true},
		{name: "no error text is not counted"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out := testCase.fixture.dispatcher(t)
			session := uniqueSessionID(t)
			for range 4 {
				_ = disp.Dispatch("loop-guard",
					failurePayload(session, "", "make", testCase.failure, testCase.isInterrupt))
			}
			assertSteer(t, steerCase{name: testCase.name, want: "none"}, out.String())
			if logs := (eventlog.Log{Dir: disp.skillGate().Store.Dir}).Logs(
				session,
			); len(
				logs,
			) != 0 {
				t.Fatalf("events = %v, want none", logs)
			}
		})
	}
}

func TestLoopGuard_TurnRowsRecord(t *testing.T) {
	t.Parallel()

	disp, _ := steerFixture{}.dispatcher(t)
	session := uniqueSessionID(t)
	log := eventlog.Log{Dir: disp.skillGate().Store.Dir}
	t.Cleanup(func() { _ = os.Remove(log.Path(session, "")) })
	payload := fmt.Appendf(nil, `{"session_id":%q,"prompt":"go"}`, session)
	_ = disp.Dispatch("user-prompt", payload)
	_ = disp.Dispatch("stop", fmt.Appendf(nil, `{"session_id":%q}`, session))
	var reasons []string
	for _, event := range log.Read(session, "") {
		if event.Kind == eventlog.KindTurn {
			reasons = append(reasons, event.Reason)
		}
	}
	if got := strings.Join(reasons, ","); got != "start,end" {
		t.Fatalf("turn events = %q, want start,end", got)
	}
}

func TestLoopGuard_Wiring(t *testing.T) {
	t.Parallel()

	got := map[string]string{}
	for _, event := range Events() {
		got[event.Mode] = event.Host
	}
	if got["loop-guard"] != "PostToolUseFailure" {
		t.Fatalf("wiring = %v, want loop-guard on PostToolUseFailure", got)
	}
	if host, ok := got["loop-turn"]; ok {
		t.Fatalf("loop-turn is wired on %s, want it dropped", host)
	}
}
