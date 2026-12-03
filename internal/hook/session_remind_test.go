package hook

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

func TestSessionTrackerBlockOrRemind(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	const span = 5 * time.Minute
	tracker := newSessionTracker("remind-test")
	if got := tracker.BlockOrRemind("main", "k", span, 3); got != marker.VerdictBlock {
		t.Fatalf("first = %v, want block", got)
	}
	tracker.BumpCalls("main")
	if got := tracker.BlockOrRemind("main", "k", span, 3); got != marker.VerdictQuiet {
		t.Fatalf("repeat = %v, want quiet", got)
	}
	for range 2 {
		tracker.BumpCalls("main")
	}
	if got := tracker.BlockOrRemind("main", "k", span, 3); got != marker.VerdictRemind {
		t.Fatalf("after three calls = %v, want remind", got)
	}
	if got := tracker.BlockOrRemind("sub", "k2", span, 3); got != marker.VerdictBlock {
		t.Fatalf("other key = %v, want block", got)
	}
}

func TestSessionTrackerRemindAgesByMtime(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	const span = 5 * time.Minute
	tracker := newSessionTracker("age-test")
	tracker.BlockOrRemind("main", "k", span, 3)
	aged := time.Now().Add(-span - time.Second)
	if err := os.Chtimes(tracker.markerPath(marker.RemindPrefix+"k"), aged, aged); err != nil {
		t.Fatal(err)
	}
	if got := tracker.BlockOrRemind("main", "k", span, 3); got != marker.VerdictRemind {
		t.Fatalf("aged marker = %v, want remind", got)
	}
}

func TestSessionTrackerCleanupRemovesRemindMarkers(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	tracker := newSessionTracker("clean-test")
	tracker.BlockOrRemind("main", "k", time.Minute, 3)
	tracker.BumpCalls("main")
	tracker.Cleanup()
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("markers left after cleanup: %d", len(entries))
	}
}

type recordingSink struct{ deny, adds []string }

func (sink *recordingSink) Add(_, text string)  { sink.adds = append(sink.adds, text) }
func (sink *recordingSink) Deny(_, text string) { sink.deny = append(sink.deny, text) }
func (sink *recordingSink) Warn(string)         {}

type searchPayload struct{ agent string }

func (in searchPayload) Agent() string { return in.agent }

func TestEngineRemindsThroughTheRealTracker(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	const span = 5 * time.Minute
	row := trigger.Row[searchPayload]{
		ID:        "search",
		Event:     "Pre",
		Frequency: trigger.BlockThenRemind,
		Action:    trigger.Deny,
		Window:    span,
		Calls:     3,
		Key:       func(searchPayload) string { return "intent" },
		Produce:   func(searchPayload) (trigger.Emission, error) { return trigger.Emission{Text: "deny"}, nil },
		Remind: func(searchPayload) (trigger.Emission, error) {
			return trigger.Emission{Text: "remind"}, nil
		},
	}
	sink := &recordingSink{}
	engine := trigger.Engine[searchPayload]{
		Rows: []trigger.Row[searchPayload]{
			{ID: "count", Event: "Pre", Action: trigger.Count}, row,
		},
		Markers: newSessionTracker("engine-test"),
		Sink:    sink,
	}
	run := func(count int) {
		for range count {
			if err := engine.Run("", []searchPayload{{}}); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(2)
	if len(sink.deny) != 1 || len(sink.adds) != 0 {
		t.Fatalf("after two calls deny=%v adds=%v, want one deny", sink.deny, sink.adds)
	}
	run(2)
	if len(sink.adds) != 1 || sink.adds[0] != "remind" {
		t.Fatalf("after four calls adds=%v, want one reminder", sink.adds)
	}
	run(1)
	aged := time.Now().Add(-span - time.Second)
	markers, err := filepath.Glob(filepath.Join(os.TempDir(), marker.RemindPrefix+"search*"))
	if err != nil || len(markers) != 1 {
		t.Fatalf("remind markers = %v, %v, want one", markers, err)
	}
	if err = os.Chtimes(markers[0], aged, aged); err != nil {
		t.Fatal(err)
	}
	run(1)
	if len(sink.adds) != 2 {
		t.Fatalf("after aging adds=%v, want a second reminder", sink.adds)
	}
}
