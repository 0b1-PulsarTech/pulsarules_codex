package lintformat

import (
	"net/url"
	"strings"
	"unicode"
)

func sarifPath(uri string) string {
	if uri == "" {
		return ""
	}
	if scheme, _, found := strings.Cut(uri, "://"); found && isURIScheme(scheme) {
		if !strings.EqualFold(scheme, "file") {
			return ""
		}
		parsed, err := url.Parse(uri)
		if err != nil {
			return ""
		}
		return parsed.Path
	}
	if rest, found := strings.CutPrefix(uri, "file:"); found {
		uri = rest
	}
	decoded, err := url.PathUnescape(uri)
	if err != nil {
		return uri
	}
	return decoded
}

func isURIScheme(text string) bool {
	if text == "" || !unicode.IsLetter(rune(text[0])) {
		return false
	}
	return !strings.ContainsFunc(text, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char) &&
			!strings.ContainsRune("+-.", char)
	})
}
