package subagentcfg

import (
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Entry struct {
	Models map[string]map[string]string `yaml:"models"`
}

func (entry Entry) Overlaid(private Entry) Entry {
	if len(entry.Models) == 0 && len(private.Models) == 0 {
		return Entry{}
	}
	merged := map[string]map[string]string{}
	for _, source := range []map[string]map[string]string{entry.Models, private.Models} {
		for host, tiers := range source {
			if merged[host] == nil {
				merged[host] = map[string]string{}
			}
			maps.Copy(merged[host], tiers)
		}
	}
	return Entry{Models: merged}
}

func (entry Entry) TierModels() subagent.Models {
	models := subagent.Models{}
	for host, tiers := range entry.Models {
		models[subagent.Host(host)] = subagent.TierModels{}
		for tier, model := range tiers {
			models[subagent.Host(host)][knowledge.SubagentTier(tier)] = strings.TrimSpace(model)
		}
	}
	return models
}

func (entry Entry) Check(root *strictyaml.Field, problems *strictyaml.Problems) {
	hosts := make([]string, 0, len(subagent.ModelHosts()))
	for _, host := range subagent.ModelHosts() {
		hosts = append(hosts, string(host))
	}
	models := root.Key("subagents").Key("models")
	for _, host := range slices.Sorted(maps.Keys(entry.Models)) {
		at := models.Key(host)
		if !slices.Contains(hosts, host) {
			problems.Report(at, "unknown host %q (want %s)",
				strictyaml.ClipValue(host), strings.Join(hosts, " or "))
			continue
		}
		for _, tier := range slices.Sorted(maps.Keys(entry.Models[host])) {
			checkTier(at.Key(tier), problems, tier, entry.Models[host][tier])
		}
	}
}

func checkTier(at *strictyaml.Field, problems *strictyaml.Problems, tier, model string) {
	known := []string{
		string(knowledge.TierFast), string(knowledge.TierStandard), string(knowledge.TierDeep),
	}
	switch {
	case !slices.Contains(known, tier):
		problems.Report(at, "unknown tier %q (want fast, standard or deep)",
			strictyaml.ClipValue(tier))
	case strings.TrimSpace(model) == "":
		problems.Report(at, "must not be empty")
	}
}
