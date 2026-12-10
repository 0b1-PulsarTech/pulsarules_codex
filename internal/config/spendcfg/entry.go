package spendcfg

import (
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
)

type Entry struct {
	Rates map[string]spend.Rate `yaml:"rates"`
}

func (entry Entry) Overlaid(private Entry) Entry {
	merged := map[string]spend.Rate{}
	maps.Copy(merged, entry.Rates)
	for model, rate := range private.Rates {
		merged[model] = rate.Over(merged[model])
	}
	if len(merged) == 0 {
		return Entry{}
	}
	return Entry{Rates: merged}
}

func (entry Entry) SpendRates() spend.Rates {
	return spend.Rates(maps.Clone(entry.Rates))
}

func (entry Entry) Check(root *strictyaml.Field, problems *strictyaml.Problems) {
	rates := root.Key("spend").Key("rates")
	for _, model := range slices.Sorted(maps.Keys(entry.Rates)) {
		at := rates.Key(model)
		rate := entry.Rates[model]
		if strings.TrimSpace(model) == "" {
			problems.Report(at, "model id must not be empty")
		}
		if slices.Min([]float64{
			rate.Input, rate.Output, rate.Cache.Read, rate.Cache.Write5m, rate.Cache.Write1h,
		}) < 0 {
			problems.Report(at, "a rate must not be negative")
		}
	}
}
