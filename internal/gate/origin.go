package gate

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"

type Origin struct {
	Layer gatecfg.Layer `json:"layer"`
	Key   gatecfg.Key   `json:"key,omitempty"`
}

func OriginsOf(
	layers map[gatecfg.Key]gatecfg.Layer, base gatecfg.Layer, keys ...gatecfg.Key,
) []Origin {
	var origins []Origin
	if base != "" {
		origins = append(origins, Origin{Layer: base})
	}
	for _, key := range keys {
		if layer, isSet := layers[key]; isSet {
			origins = append(origins, Origin{Layer: layer, Key: key})
		}
	}
	return origins
}

func (input Input) rangeKey() gatecfg.Key {
	if _, isSet := input.Layers[gatecfg.KeyRange]; isSet {
		return gatecfg.KeyRange
	}
	return gatecfg.KeyTarget
}
