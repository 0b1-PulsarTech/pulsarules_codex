package skillrank

import (
	"slices"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func benchSignals() Signals {
	return Signals{
		Prompt: "Persist the side effect with the same commit and ship it asynchronously",
		Turns: []string{
			"we should wrap the provider client with retries",
			"run the tests after the change",
		},
		Tools:    []string{"Bash", "Edit"},
		Files:    []string{"/work/acme/internal/outbox/relay.go"},
		Thinking: "The relay worker must be idempotent so a delivered twice event is harmless.",
	}
}

func reportP95(b *testing.B, samples []time.Duration) {
	b.Helper()
	slices.Sort(samples)
	b.ReportMetric(float64(samples[len(samples)*95/100]), "p95-ns")
}

func BenchmarkRankWarm(b *testing.B) {
	ranker := realRanker(b)
	signals := benchSignals()
	samples := make([]time.Duration, 0, b.N)
	b.ResetTimer()
	for b.Loop() {
		start := time.Now()
		ranker.Rank(signals, Options{})
		samples = append(samples, time.Since(start))
	}
	reportP95(b, samples)
}

func BenchmarkRankCold(b *testing.B) {
	signals := benchSignals()
	samples := make([]time.Duration, 0, b.N)
	b.ResetTimer()
	for b.Loop() {
		start := time.Now()
		index, _, err := knowledge.Load("")
		if err != nil {
			b.Fatalf("load: %v", err)
		}
		New(index).Rank(signals, Options{})
		samples = append(samples, time.Since(start))
	}
	reportP95(b, samples)
}
