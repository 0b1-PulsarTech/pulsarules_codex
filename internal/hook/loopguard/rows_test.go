package loopguard

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type fakeInput struct {
	agent string
	fail  Failure
}

func (in fakeInput) Agent() string { return in.agent }

type harness struct {
	spec    Spec[fakeInput]
	claimed map[string]bool
	isFresh bool
}

func newHarness(t *testing.T, settings hookcfg.LoopGuard) *harness {
	t.Helper()
	harn := &harness{claimed: map[string]bool{}}
	harn.spec = Spec[fakeInput]{
		Settings: settings,
		Texts:    templates.New(os.DirFS("../../../knowledge/templates")),
		Log:      eventlog.Log{Dir: t.TempDir()},
		Failure:  func(in fakeInput) Failure { return in.fail },
		Session:  func(fakeInput) string { return "s1" },
		Claim: func(in fakeInput) bool {
			first := harn.isFresh || !harn.claimed[in.agent]
			harn.claimed[in.agent] = true
			return first
		},
		Starts: func(fakeInput) bool { return true },
		Ends:   func(fakeInput) bool { return true },
	}
	return harn
}

func (harn *harness) fire(t *testing.T, id string, in fakeInput) string {
	t.Helper()
	for _, row := range Rows(harn.spec) {
		if row.ID != id {
			continue
		}
		if !row.Match(in) {
			return ""
		}
		emission, err := row.Produce(in)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		return emission.Text
	}
	t.Fatalf("no row %s", id)
	return ""
}

func failing(command string) fakeInput {
	return fakeInput{
		fail: Failure{Tool: "Bash", Input: command, Error: "Exit code 1\nFAIL after 0.5s"},
	}
}

var _ trigger.Payload = fakeInput{}

func TestRows_ThirdRepeatNotesOnce(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	got := make([]bool, 0, 5)
	for range 5 {
		got = append(got, harn.fire(t, "loop-failure", failing("go test ./...")) != "")
	}
	want := []bool{false, false, true, false, false}
	if len(got) != len(want) || got[2] != true || got[0] || got[1] || got[3] || got[4] {
		t.Fatalf("notes = %v, want %v", got, want)
	}
	sum := eventlog.Summarize(harn.spec.Log.Logs("s1"))
	if sum.LoopNotes != 1 || sum.LoopSilent != 2 {
		t.Fatalf("summary = %+v, want 1 note and 2 silent", sum)
	}
}

func TestRows_NoteText(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	var text string
	for range 3 {
		text = harn.fire(t, "loop-failure", failing("go test ./..."))
	}
	for _, want := range []string{"Bash: go test ./...", "3 times", "Do not retry"} {
		if !strings.Contains(text, want) {
			t.Fatalf("note = %q, want containing %q", text, want)
		}
	}
}

func TestRows_DistinctFailuresDoNotAdd(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	for _, command := range []string{"a", "b", "c", "d"} {
		if text := harn.fire(t, "loop-failure", failing(command)); text != "" {
			t.Fatalf("note for distinct command %q: %q", command, text)
		}
	}
}

func TestRows_SecondLoopInTurnIsSilent(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{Max: new(2)})
	texts := make([]string, 0, 4)
	for _, command := range []string{"a", "a", "b", "b"} {
		texts = append(texts, harn.fire(t, "loop-failure", failing(command)))
	}
	if texts[1] == "" || texts[3] != "" {
		t.Fatalf("notes = %q, want the first loop noted and the second silent", texts)
	}
	if sum := eventlog.Summarize(
		harn.spec.Log.Logs("s1"),
	); sum.LoopNotes != 1 ||
		sum.LoopSilent != 1 {
		t.Fatalf("summary = %+v, want 1 note and 1 silent", sum)
	}
}

func TestRows_AgentsCountApart(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	for _, agent := range []string{"", "sub-1", "", "sub-1", "", "sub-1"} {
		in := failing("make")
		in.agent = agent
		harn.fire(t, "loop-failure", in)
	}
	for _, agent := range []string{"", "sub-1"} {
		if got := len(harn.spec.Log.Read("s1", agent)); got != 4 {
			t.Fatalf("agent %q events = %d, want 3 failures and 1 loop", agent, got)
		}
	}
}

func TestRows_Off(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{Mode: hookcfg.ModeOff})
	for range 4 {
		if text := harn.fire(t, "loop-failure", failing("make")); text != "" {
			t.Fatalf("note while off: %q", text)
		}
	}
	if got := harn.spec.Log.Logs("s1"); len(got) != 0 {
		t.Fatalf("events while off = %v, want none", got)
	}
}

func TestRows_ZeroFailureIsIgnored(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	if text := harn.fire(t, "loop-failure", fakeInput{}); text != "" {
		t.Fatalf("note for a call with no failure: %q", text)
	}
}

func overrunLog(t *testing.T, harn *harness) {
	t.Helper()
	now := time.Now()
	past := turnEvents(now.Add(-48*time.Hour), 4*time.Minute, 5*time.Minute, 6*time.Minute)
	past = append(past, eventlog.Event{
		Kind: eventlog.KindTurn, Reason: eventlog.TurnStart, At: now.Add(-14 * time.Minute).Unix(),
	})
	if err := harn.spec.Log.Append("s1", "", past...); err != nil {
		t.Fatal(err)
	}
}

func TestRows_TurnBackstopOnFailure(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	overrunLog(t, harn)
	if sub := harn.fire(t, "loop-failure", failing("a")); !strings.Contains(sub, "14 minutes") ||
		!strings.Contains(sub, "250%") {
		t.Fatalf("turn note = %q, want 14 minutes and 250%%", sub)
	}
	if again := harn.fire(t, "loop-failure", failing("b")); again != "" {
		t.Fatalf("second turn note in the same turn: %q", again)
	}
	sub := failing("c")
	sub.agent = "sub-1"
	if got := harn.fire(t, "loop-failure", sub); got != "" {
		t.Fatalf("turn note for a subagent: %q", got)
	}
}

func TestRows_TurnBackstopOnPrompt(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	overrunLog(t, harn)
	if got := harn.fire(t, "loop-turn-start", fakeInput{}); !strings.Contains(got, "14 minutes") {
		t.Fatalf("prompt note = %q, want the overrun turn", got)
	}
}

func TestRows_NoRowOnSuccessfulCalls(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	for _, row := range Rows(harn.spec) {
		if row.Event == "PostToolUse" {
			t.Fatalf("row %s fires on every successful call", row.ID)
		}
	}
}

func TestRows_SubagentLoopNotedWithFreshClaim(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	var text string
	for range 3 {
		in := failing("make")
		in.agent = "sub-1"
		text = harn.fire(t, "loop-failure", in)
	}
	if !strings.Contains(text, "make") {
		t.Fatalf("note = %q, want the subagent loop noted", text)
	}
}

func TestRows_SecondAgentLoopIsNoted(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	var notes []string
	for _, agent := range []string{"", "sub-1"} {
		for range 3 {
			in := failing("make")
			in.agent = agent
			if text := harn.fire(t, "loop-failure", in); text != "" {
				notes = append(notes, agent)
			}
		}
	}
	if len(notes) != 2 {
		t.Fatalf("noted agents = %q, want the main agent and sub-1", notes)
	}
}

func TestRows_SecondLoopNotedAfterReset(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{Max: new(2)})
	for _, command := range []string{"a", "a", "b", "b"} {
		harn.fire(t, "loop-failure", failing(command))
	}
	harn.claimed = map[string]bool{}
	if text := harn.fire(t, "loop-failure", failing("b")); text == "" {
		t.Fatal("no note for the second loop once the turn claim reset")
	}
	if text := harn.fire(t, "loop-failure", failing("b")); text != "" {
		t.Fatalf("second note for the same loop: %q", text)
	}
}

func TestRows_TurnRowsRecord(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	harn.fire(t, "loop-turn-start", fakeInput{})
	harn.fire(t, "loop-turn-end", fakeInput{})
	events := harn.spec.Log.Read("s1", "")
	if len(events) != 2 || events[0].Reason != eventlog.TurnStart ||
		events[1].Reason != eventlog.TurnEnd {
		t.Fatalf("events = %+v, want a start and an end", events)
	}
	if events[0].At == 0 {
		t.Fatal("start event carries no time")
	}
}

func TestRows_LaterTurnsStayQuiet(t *testing.T) {
	t.Parallel()

	harn := newHarness(t, hookcfg.LoopGuard{})
	harn.isFresh = true
	var notes int
	for range 6 {
		if harn.fire(t, "loop-failure", failing("go test ./...")) != "" {
			notes++
		}
	}
	if notes != 1 {
		t.Fatalf("notes = %d over 6 repeats in fresh turns, want 1", notes)
	}
}
