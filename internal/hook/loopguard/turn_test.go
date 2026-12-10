package loopguard

import (
	"slices"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func turnEvents(base time.Time, spans ...time.Duration) []eventlog.Event {
	events := make([]eventlog.Event, 0, 2*len(spans))
	cursor := base
	for _, span := range spans {
		events = append(events,
			eventlog.Event{Kind: eventlog.KindTurn, Reason: eventlog.TurnStart, At: cursor.Unix()},
			eventlog.Event{
				Kind: eventlog.KindTurn, Reason: eventlog.TurnEnd, At: cursor.Add(span).Unix(),
			},
		)
		cursor = cursor.Add(span + time.Hour)
	}
	return events
}

func TestOverrun(t *testing.T) {
	t.Parallel()

	now := time.Now()
	minutes := func(count int) time.Duration { return time.Duration(count) * time.Minute }
	open := func(events []eventlog.Event, age time.Duration) []eventlog.Event {
		start := now.Add(-age)
		return slices.Concat(events, []eventlog.Event{{
			Kind: eventlog.KindTurn, Reason: eventlog.TurnStart, At: start.Unix(),
		}})
	}
	history := turnEvents(now.Add(-48*time.Hour), minutes(4), minutes(5), minutes(6))
	testCases := []struct {
		name   string
		events []eventlog.Event
		want   bool
	}{
		{name: "over the multiple", events: open(history, minutes(14)), want: true},
		{name: "under the multiple", events: open(history, minutes(12))},
		{name: "no open turn", events: history},
		{
			name:   "too little history",
			events: open(turnEvents(now.Add(-48*time.Hour), minutes(4), minutes(5)), minutes(60)),
		},
		{
			name: "short median stays above the floor",
			events: open(
				turnEvents(now.Add(-48*time.Hour), time.Second, time.Second, time.Second),
				time.Minute,
			),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, _, got := Overrun(testCase.events, now, 250)
			if got != testCase.want {
				t.Fatalf("Overrun() = %v, want %v", got, testCase.want)
			}
		})
	}
}
