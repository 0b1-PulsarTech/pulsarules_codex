package trigger

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"

func FromConfig(freq hookcfg.Frequency) Frequency {
	switch freq {
	case hookcfg.FrequencyOncePerSession:
		return OncePerSession
	case hookcfg.FrequencyOncePerAgent:
		return OncePerAgent
	case hookcfg.FrequencyOncePerTurn:
		return OncePerTurn
	default:
		return EveryCall
	}
}
