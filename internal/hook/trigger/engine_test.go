package trigger

import (
	"errors"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

type fakeSink struct {
	adds  []string
	deny  []string
	warns []string
	event string
}

func (sink *fakeSink) Add(event, text string) {
	sink.event = event
	sink.adds = append(sink.adds, text)
}

func (sink *fakeSink) Deny(event, reason string) {
	sink.event = event
	sink.deny = append(sink.deny, reason)
}

func (sink *fakeSink) Warn(text string) { sink.warns = append(sink.warns, text) }

func text(value string) func(fakePayload) (Emission, error) {
	return func(fakePayload) (Emission, error) { return Emission{Text: value}, nil }
}

func groupRow(id, value string) Row[fakePayload] {
	return Row[fakePayload]{
		ID: id, Event: "E", Mode: "m", Frequency: OncePerSession, Group: "g", Produce: text(value),
	}
}

func TestEngine_Run(t *testing.T) {
	t.Parallel()

	failing := func(fakePayload) (Emission, error) { return Emission{}, errors.New("boom") }
	testCases := []struct {
		name      string
		rows      []Row[fakePayload]
		payloads  []fakePayload
		wantAdds  []string
		wantWarns []string
		wantErr   bool
	}{
		{
			name: "a context row emits its text under its event",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "PreToolUse", Mode: "m", Produce: text("hello")},
			},
			payloads: []fakePayload{{}},
			wantAdds: []string{"hello"},
		},
		{
			name: "other modes stay silent",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "PreToolUse", Mode: "other", Produce: text("hello")},
			},
			payloads: []fakePayload{{}},
		},
		{
			name: "a row with no mode runs for every mode",
			rows: []Row[fakePayload]{
				{ID: "any", Event: "E", Action: Warn, Produce: text("careful")},
			},
			payloads:  []fakePayload{{}},
			wantWarns: []string{"careful"},
		},
		{
			name: "an empty text emits nothing",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "E", Mode: "m", Produce: text("")},
			},
			payloads: []fakePayload{{}},
		},
		{
			name: "a produce error is returned and later rows still run",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "E", Mode: "m", Produce: failing},
				{ID: "b", Event: "E", Mode: "m", Produce: text("after")},
			},
			payloads: []fakePayload{{}},
			wantAdds: []string{"after"},
			wantErr:  true,
		},
		{
			name: "rows sharing a group claim once per payload",
			rows: []Row[fakePayload]{
				groupRow("a", "one"),
				groupRow("b", "two"),
			},
			payloads: []fakePayload{{}, {}},
			wantAdds: []string{"one", "two"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			markers, sink := newFakeMarkers(), &fakeSink{}
			engine := Engine[fakePayload]{
				Rows: testCase.rows, Markers: markers, Sink: sink,
			}
			err := engine.Run("m", testCase.payloads)
			if (err != nil) != testCase.wantErr {
				t.Errorf("err = %v, want error %v", err, testCase.wantErr)
			}
			assertStrings(t, "adds", sink.adds, testCase.wantAdds)
			assertStrings(t, "warns", sink.warns, testCase.wantWarns)
		})
	}
}

func TestEngine_Gates(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		row      Row[fakePayload]
		payloads []fakePayload
		wantAdds []string
	}{
		{
			name: "the match predicate gates the row",
			row: Row[fakePayload]{
				ID: "a", Event: "E", Mode: "m", Produce: text("hello"),
				Match: func(in fakePayload) bool { return in.tool == "Bash" },
			},
			payloads: []fakePayload{{tool: "Grep"}, {tool: "Bash"}},
			wantAdds: []string{"hello"},
		},
		{
			name: "an unmet requirement skips the row",
			row: Row[fakePayload]{
				ID: "a", Event: "E", Mode: "m", Produce: text("hello"),
				Requires: Requires{ProjectDir: true},
			},
			payloads: []fakePayload{{}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sink := &fakeSink{}
			engine := Engine[fakePayload]{
				Rows: []Row[fakePayload]{testCase.row}, Markers: newFakeMarkers(), Sink: sink,
			}
			if err := engine.Run("m", testCase.payloads); err != nil {
				t.Fatalf("Run: %v", err)
			}
			assertStrings(t, "adds", sink.adds, testCase.wantAdds)
		})
	}
}

func TestEngine_Settings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		row      Row[fakePayload]
		modes    map[string]hookcfg.Mode
		wantAdds []string
		wantDeny []string
	}{
		{
			name: "a deny row carries the reason",
			row: Row[fakePayload]{
				ID:      "a",
				Event:   "E",
				Mode:    "m",
				Action:  Deny,
				Produce: text("no"),
			},
			wantDeny: []string{"no"},
		},
		{
			name: "a nudge setting downgrades a deny row to context",
			row: Row[fakePayload]{
				ID:      "a",
				Event:   "E",
				Mode:    "m",
				Action:  Deny,
				Produce: text("no"),
			},
			modes:    map[string]hookcfg.Mode{"a": hookcfg.ModeNudge},
			wantAdds: []string{"no"},
		},
		{
			name:  "an off setting skips the row",
			row:   Row[fakePayload]{ID: "a", Event: "E", Mode: "m", Produce: text("hello")},
			modes: map[string]hookcfg.Mode{"a": hookcfg.ModeOff},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sink := &fakeSink{}
			engine := Engine[fakePayload]{
				Rows: []Row[fakePayload]{testCase.row}, Markers: newFakeMarkers(),
				Sink: sink, Modes: testCase.modes,
			}
			if err := engine.Run("m", []fakePayload{{}}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			assertStrings(t, "adds", sink.adds, testCase.wantAdds)
			assertStrings(t, "denies", sink.deny, testCase.wantDeny)
		})
	}
}

func TestEngine_MarkerActions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		rows      []Row[fakePayload]
		wantTurn  []string
		wantSess  []string
		wantClean int
		wantReset int
		wantPact  int
	}{
		{
			name: "a mark row writes the session marker",
			rows: []Row[fakePayload]{
				{ID: "a", Mode: "m", Action: Mark, Mark: Marker{Session: true, Name: "loaded"}},
			},
			wantSess: []string{"loaded"},
		},
		{
			name: "a mark row writes the turn marker",
			rows: []Row[fakePayload]{
				{ID: "a", Mode: "m", Action: Mark, Mark: Marker{Name: "edited"}},
			},
			wantTurn: []string{"edited"},
		},
		{
			name:      "a cleanup row clears the markers",
			rows:      []Row[fakePayload]{{ID: "a", Mode: "m", Action: Cleanup}},
			wantClean: 1,
		},
		{
			name:      "a reset row clears the turn markers",
			rows:      []Row[fakePayload]{{ID: "a", Mode: "m", Action: ResetTurn}},
			wantReset: 1,
		},
		{
			name:     "a compact row compacts the markers",
			rows:     []Row[fakePayload]{{ID: "a", Mode: "m", Action: Compact}},
			wantPact: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			markers := newFakeMarkers()
			engine := Engine[fakePayload]{Rows: testCase.rows, Markers: markers, Sink: &fakeSink{}}
			if err := engine.Run("m", []fakePayload{{}}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			got := [3]int{markers.cleanups, markers.resets, markers.compacts}
			if want := [3]int{
				testCase.wantClean,
				testCase.wantReset,
				testCase.wantPact,
			}; got != want {
				t.Errorf("cleanups/resets/compacts = %v, want %v", got, want)
			}
			for _, name := range testCase.wantTurn {
				if !markers.turn[name] {
					t.Errorf("turn marker %q not written", name)
				}
			}
			for _, name := range testCase.wantSess {
				if !markers.session[name] {
					t.Errorf("session marker %q not written", name)
				}
			}
		})
	}
}

func assertStrings(t *testing.T, label string, got, want []string) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", label, got, want)
	}
}

func TestEngine_FrequencyAcrossRuns(t *testing.T) {
	t.Parallel()

	row := Row[fakePayload]{
		ID: "a", Event: "E", Mode: "m", Frequency: OncePerSession, Produce: text("hello"),
	}
	markers, sink := newFakeMarkers(), &fakeSink{}
	engine := Engine[fakePayload]{Rows: []Row[fakePayload]{row}, Markers: markers, Sink: sink}

	_ = engine.Run("m", []fakePayload{{}})
	_ = engine.Run("m", []fakePayload{{}})

	assertStrings(t, "adds", sink.adds, []string{"hello"})
}

func TestEngine_ContentFrequencyUsesTheEmissionKey(t *testing.T) {
	t.Parallel()

	produce := func(in fakePayload) (Emission, error) {
		return Emission{Text: in.text, Key: "fixed"}, nil
	}
	row := Row[fakePayload]{
		ID:        "a",
		Event:     "E",
		Mode:      "m",
		Frequency: OncePerContent,
		Produce:   produce,
	}
	markers, sink := newFakeMarkers(), &fakeSink{}
	engine := Engine[fakePayload]{Rows: []Row[fakePayload]{row}, Markers: markers, Sink: sink}

	_ = engine.Run("m", []fakePayload{{text: "x"}, {text: "y"}})

	assertStrings(t, "adds", sink.adds, []string{"x"})
}

func TestEngine_FailedProduceKeepsTheGate(t *testing.T) {
	t.Parallel()

	broken := true
	produce := func(fakePayload) (Emission, error) {
		if broken {
			return Emission{}, errors.New("template missing")
		}
		return Emission{Text: "hello"}, nil
	}
	row := Row[fakePayload]{
		ID:        "a",
		Event:     "E",
		Mode:      "m",
		Frequency: OncePerTurn,
		Produce:   produce,
	}
	sink := &fakeSink{}
	engine := Engine[fakePayload]{
		Rows:    []Row[fakePayload]{row},
		Markers: newFakeMarkers(),
		Sink:    sink,
	}

	if err := engine.Run("m", []fakePayload{{}}); err == nil {
		t.Fatal("Run with a failing produce = nil, want an error")
	}
	broken = false
	_ = engine.Run("m", []fakePayload{{}})

	assertStrings(t, "adds", sink.adds, []string{"hello"})
}
