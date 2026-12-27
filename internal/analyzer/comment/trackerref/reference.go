package trackerref

import (
	"slices"
	"strings"
)

type finder struct {
	standards []string
}

func newFinder(standards []string) finder { return finder{standards: standards} }

func (find finder) find(text string) (string, bool) {
	words := wordsOf(text)
	for idx, current := range words {
		previous := ""
		if idx > 0 {
			previous = words[idx-1].text
		}
		if previous == "request" && (idx < 2 || !isPullVerb(words[idx-2].text)) {
			previous = ""
		}
		if ref := find.reference(current, previous); ref != "" {
			if strings.HasPrefix(ref, "#") && len(ref) > 2 && namesColour(words) {
				continue
			}
			return ref, true
		}
	}
	return "", false
}

func (find finder) reference(current word, previous string) string {
	text := current.text
	if strings.Contains(text, "://") {
		if find.isTrackerURL(text) {
			return text
		}
		return ""
	}
	if repository, number, found := strings.Cut(text, "#"); found && isNumber(number) {
		if strings.Contains(repository, "/") ||
			(repository == "" && !slices.Contains(find.standards, previous) &&
				isIssue(number, previous)) {
			return text
		}
		return ""
	}
	if isNumber(strings.TrimPrefix(text, "!")) && isCited(current, previous) {
		return previous + " " + text
	}
	for part := range strings.SplitSeq(text, "/") {
		if find.isCardKey(part) {
			return part
		}
	}
	return ""
}

func (find finder) isTrackerURL(url string) bool {
	path, _, _ := strings.Cut(url, "#")
	path, _, _ = strings.Cut(path, "?")
	segments := strings.Split(path, "/")
	for idx := 1; idx < len(segments); idx++ {
		switch segments[idx-1] {
		case "pull", "pulls", "pull-requests", "issues", "issue", "merge_requests", "work_items",
			"browse":
			if isNumber(segments[idx]) || find.isCardKey(segments[idx]) {
				return true
			}
		}
	}
	return false
}

func (find finder) isCardKey(token string) bool {
	const minKey, maxNumber = 2, 6
	key, number, found := strings.Cut(token, "-")
	if !found || len(key) < minKey || len(number) > maxNumber || !isNumber(number) {
		return false
	}
	for idx, char := range key {
		isUpper := char >= 'A' && char <= 'Z'
		if !isUpper && (idx < minKey || char < '0' || char > '9') {
			return false
		}
	}
	return !slices.Contains(find.standards, key)
}

func isIssue(number, previous string) bool {
	if isTrackerWord(strings.ToLower(previous)) {
		return true
	}
	// A hash with six or eight digits is a colour, and "#1" alone is a rank.
	const minDigits, colourDigits, alphaDigits = 2, 6, 8
	return len(number) >= minDigits && len(number) != colourDigits &&
		len(number) != alphaDigits && !isOrdinalNoun(strings.ToLower(previous))
}

func isCited(current word, previous string) bool {
	const minDigits = 2
	if len(strings.TrimPrefix(current.text, "!")) < minDigits {
		return false
	}
	switch previous {
	case "PR", "PRs", "MR", "MRs", "request":
		return true
	case "issue", "Issue", "ticket", "Ticket", "bug", "Bug":
		// "issue 45 requests" is a verb, so the number has to end the clause.
		return current.endsClause
	}
	return false
}

func isTrackerWord(word string) bool {
	switch word {
	case "fix", "fixes", "fixed", "close", "closes", "closed", "resolve", "resolves", "resolved",
		"ref", "refs", "see", "issue", "issues", "ticket", "card", "bug", "pr", "mr", "request":
		return true
	}
	return false
}

func isOrdinalNoun(word string) bool {
	switch word {
	case "step", "item", "clause", "rule", "number", "case", "option", "phase", "section", "point",
		"line", "row", "column", "slot", "attempt", "rank", "example", "test", "note", "chapter",
		"part", "level", "version", "player", "port", "job", "worker", "page":
		return true
	}
	return false
}

func namesColour(words []word) bool {
	return slices.ContainsFunc(words, func(current word) bool {
		switch strings.ToLower(current.text) {
		case "color", "colour", "colors", "colours", "hex", "rgb", "background", "border", "fill":
			return true
		}
		return false
	})
}

func isPullVerb(word string) bool {
	return strings.EqualFold(word, "pull") || strings.EqualFold(word, "merge")
}

func isNumber(text string) bool {
	return text != "" && strings.Trim(text, "0123456789") == ""
}
