package review

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

type News struct {
	Text   string
	Tell   []marker.Mark
	Judged []marker.Scope
	// Kept are the marks of every finding still there in the judged scopes.
	Kept []marker.Mark
}

type Ledger struct{ held []holding }

type holding struct {
	store marker.Reminders
	agent string
	news  News
}

func (ledger *Ledger) Offer(
	store marker.Reminders, agent string, news func(func(marker.Mark) bool) News,
) string {
	got := news(func(mark marker.Mark) bool {
		return store.Told(agent, mark) || slices.ContainsFunc(ledger.held, func(held holding) bool {
			return held.store == store && held.agent == agent &&
				slices.Contains(held.news.Tell, mark)
		})
	})
	ledger.held = append(ledger.held, holding{store: store, agent: agent, news: got})
	return got.Text
}

func (ledger *Ledger) Settle(sent string) {
	// Markers are written only now, so a finding whose output was lost is told again.
	for _, held := range ledger.held {
		isSent := held.news.Text == "" || strings.Contains(sent, held.news.Text)
		if held.store.Release(held.agent, held.news.Judged, held.news.Kept) || !isSent {
			held.store.ForgetEmissions()
		}
		if !isSent {
			continue
		}
		for _, mark := range held.news.Tell {
			held.store.Tell(held.agent, mark)
		}
	}
	ledger.held = nil
}
