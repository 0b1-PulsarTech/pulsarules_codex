package skillrank

import (
	"math"
	"slices"
)

type textSource struct {
	origin Source
	weight float64
	stems  map[string]struct{}
}

func buildSources(signals Signals) []textSource {
	const (
		promptWeight   = 1.0
		turnWeight     = 0.8
		thinkingWeight = 0.6
		toolWeight     = 0.3
		turnDecay      = 0.5
		maxTurns       = 6
	)
	sources := []textSource{newSource(SourcePrompt, promptWeight, signals.Prompt)}
	turns := signals.Turns[max(0, len(signals.Turns)-maxTurns):]
	age := 0.0
	for _, turn := range slices.Backward(turns) {
		weight := turnWeight * math.Pow(turnDecay, age)
		sources = append(sources, newSource(SourceTurn, weight, turn))
		age++
	}
	sources = append(sources, newSource(SourceThinking, thinkingWeight, signals.Thinking))
	for _, tool := range signals.Tools {
		sources = append(sources, newSource(SourceTool, toolWeight, tool))
	}
	return sources
}

func newSource(origin Source, weight float64, text string) textSource {
	const maxTextRunes = 4000
	if runes := []rune(text); len(runes) > maxTextRunes {
		text = string(runes[:maxTextRunes])
	}
	stems := map[string]struct{}{}
	for _, word := range tokenize(text) {
		stems[word] = struct{}{}
	}
	return textSource{origin: origin, weight: weight, stems: stems}
}
