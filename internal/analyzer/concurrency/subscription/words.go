package subscription

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/language"

type words struct {
	subscribes []string
	releases   []string
	ignored    []string
}

func vocabulary(lang language.ID) (words, bool) {
	ignored := []string{"err", "ok", "_"}
	switch lang {
	case language.Go:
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
			ignored: ignored,
		}, true
	case language.Python:
		return words{
			subscribes: []string{"subscribe", "add_observer", "add_listener"},
			releases: []string{
				"close", "unsubscribe", "unregister", "cancel", "stop", "dispose", "remove",
			},
			ignored: ignored,
		}, true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return words{
			subscribes: []string{"subscribe", "addObserver", "addListener"},
			releases: []string{
				"close", "unsubscribe", "unregister", "cancel", "stop", "dispose", "remove", "off",
			},
			ignored: ignored,
		}, true
	case language.Dart:
		return words{
			subscribes: []string{"listen", "subscribe"},
			releases: []string{
				"cancel", "close", "unsubscribe", "unregister", "stop", "dispose", "remove",
			},
			ignored: ignored,
		}, true
	}
	return words{}, false
}
