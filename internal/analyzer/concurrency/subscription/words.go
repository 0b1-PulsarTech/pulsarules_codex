package subscription

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/language"

type words struct {
	subscribes []string
	releases   []string
	ignored    []string
}

func vocabulary(lang language.ID) (words, bool) {
	if lang == language.Go {
		return words{
			subscribes: []string{
				"Subscribe",
				"Subscriber",
				"NewSubscriber",
				"AddObserver",
				"AddListener",
			},
			releases: []string{
				"Close", "Unsubscribe", "Unregister", "Cancel", "Stop", "Drain", "Dispose",
			},
			ignored: []string{"err", "ok", "_"},
		}, true
	}
	return words{}, false
}
