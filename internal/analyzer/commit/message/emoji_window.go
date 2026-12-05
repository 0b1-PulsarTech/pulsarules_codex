package message

import (
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/commitmsg"
)

// A window becomes git log -n, which rejects anything above MaxInt32, and the history reader
// adds one for a dropped HEAD. 100000 subjects is far past any real history check.
const maxEmojiWindow = 100000

type emojiWindowConfig struct {
	HardWindow  int
	SoftWindow  int
	Suggestions int
}

func defaultEmojiWindowConfig() emojiWindowConfig {
	const (
		hardWindow  = 5
		softWindow  = 20
		suggestions = 7
	)
	return emojiWindowConfig{
		HardWindow:  hardWindow,
		SoftWindow:  softWindow,
		Suggestions: suggestions,
	}
}

func HistoryWindow(params pass.ParamSet) int {
	config := defaultEmojiWindowConfig().merge(params)
	// The wider window, so neither emoji rule sees fewer subjects than it counts.
	return max(config.HardWindow, config.SoftWindow)
}

func (cfg emojiWindowConfig) merge(params pass.ParamSet) emojiWindowConfig {
	merged, _ := windowSchema(cfg).Decode(params)
	merged.HardWindow = min(merged.HardWindow, maxEmojiWindow)
	merged.SoftWindow = min(merged.SoftWindow, maxEmojiWindow)
	return merged
}

func windowSchema(defaults emojiWindowConfig) pass.Schema[emojiWindowConfig] {
	return pass.NewSchema(
		pass.Int(
			ParamEmojiHardWindow, "recent commits in which an emoji may not repeat",
			defaults.HardWindow,
			func(cfg *emojiWindowConfig, value int) { cfg.HardWindow = value },
		).LoosensWhenLowered(),
		pass.Int(
			ParamEmojiSoftWindow,
			"recent commits in which a repeated emoji is only advised against",
			defaults.SoftWindow,
			func(cfg *emojiWindowConfig, value int) { cfg.SoftWindow = value },
		).LoosensWhenLowered(),
		pass.Int(
			ParamEmojiSuggestions, "unused emojis offered when one repeats", defaults.Suggestions,
			func(cfg *emojiWindowConfig, value int) { cfg.Suggestions = value },
		),
	)
}

func (check emojiCheck) validateWindow() []finding.Finding {
	if len(check.message.LeadingEmojis) == 0 {
		return nil
	}
	current := check.message.LeadingEmojis[0]

	if slices.Contains(check.recentEmojis(check.config.HardWindow), current) {
		return []finding.Finding{check.reporters[ruleEmojiRepeat].NewWithSuggestion(
			"emoji :"+current+": already appears in the last "+
				strconv.Itoa(check.config.HardWindow)+
				" commits; every commit in that window needs a distinct emoji",
			check.suggestionText(),
		)}
	}
	if slices.Contains(check.recentEmojis(check.config.SoftWindow), current) {
		return []finding.Finding{check.reporters[ruleEmojiSoftRepeat].NewWithSuggestion(
			"emoji :"+current+": was used within the last "+strconv.Itoa(check.config.SoftWindow)+
				" commits; a fresher one would read better",
			check.suggestionText(),
		)}
	}
	return nil
}

func (check emojiCheck) recentEmojis(window int) []string {
	history := check.history
	if window <= 0 || len(history) == 0 {
		return nil
	}
	if len(history) > window {
		// Subjects arrive oldest-first, so the window is the tail of the slice.
		history = history[len(history)-window:]
	}
	shortcodes := make([]string, 0, len(history))
	for _, subject := range history {
		if emojis := commitmsg.Parse(subject).LeadingEmojis; len(emojis) > 0 {
			shortcodes = append(shortcodes, emojis[0])
		}
	}
	return shortcodes
}
