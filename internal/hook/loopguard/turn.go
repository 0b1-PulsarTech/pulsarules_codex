package loopguard

import (
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

func Overrun(
	events []eventlog.Event, now time.Time, percent int,
) (elapsed, median time.Duration, isOver bool) {
	const minHistory, floor = 3, 2 * time.Minute
	var spans []time.Duration
	var openAt int64
	for _, event := range events {
		if event.Kind != eventlog.KindTurn {
			continue
		}
		switch {
		case event.Reason == eventlog.TurnStart:
			openAt = event.At
		case openAt > 0 && event.At >= openAt:
			spans = append(spans, time.Duration(event.At-openAt)*time.Second)
			openAt = 0
		default:
			openAt = 0
		}
	}
	if openAt == 0 || len(spans) < minHistory {
		return 0, 0, false
	}
	slices.Sort(spans)
	median = spans[len(spans)/2]
	elapsed = now.Sub(time.Unix(openAt, 0))
	limit := max(median*time.Duration(percent)/100, floor)
	return elapsed, median, elapsed > limit
}
