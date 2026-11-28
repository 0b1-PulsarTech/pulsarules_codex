package effectassign

import "slices"

func browserGlobals() []string {
	return []string{
		"window", "document", "navigator", "localStorage", "sessionStorage",
		"location", "matchMedia", "globalThis", "self",
	}
}

func plainWords() []string {
	return []string{"true", "false", "null", "undefined", "NaN", "Infinity", "this"}
}

func readsState(value string) bool {
	// An effect that reads the browser must stay an effect, so a browser global rules it out.
	reads := false
	for idx := 0; idx < len(value); {
		word, end := wordAt(value, idx)
		if word == "" {
			idx++
			continue
		}
		member := idx > 0 && value[idx-1] == '.'
		idx = end
		if slices.Contains(browserGlobals(), word) {
			return false
		}
		reads = reads || !member && !isPlain(word)
	}
	return reads
}

func wordAt(value string, from int) (string, int) {
	end := from
	for end < len(value) && isWord(value[end]) {
		end++
	}
	return value[from:end], end
}

func isPlain(word string) bool {
	return word[0] >= '0' && word[0] <= '9' || slices.Contains(plainWords(), word)
}
