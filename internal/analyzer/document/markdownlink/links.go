package markdownlink

import (
	"net/url"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/markdown"
)

type link struct {
	line   int
	target string
}

func linksIn(src string) []link {
	src = withoutComments(src)
	code := markdown.CodeIn(".md", src)
	var links []link
	offset, number := 0, 0
	for text := range strings.SplitAfterSeq(src, "\n") {
		number++
		if target, isDefined := definition(text); isDefined && !code.Possible(offset) {
			links = append(links, link{number, target})
		}
		for at := 0; ; {
			found := strings.Index(text[at:], "](")
			if found < 0 {
				break
			}
			at += found + len("](")
			target, isClosed := destination(text[at:])
			// Only what no reading of the Markdown takes for code is a link for sure.
			if isClosed && !code.Possible(offset+at-1) {
				links = append(links, link{number, target})
			}
		}
		offset += len(text)
	}
	return links
}

func definition(text string) (string, bool) {
	const maxIndent = 3
	body := strings.TrimLeft(text, " ")
	if len(text)-len(body) > maxIndent || !strings.HasPrefix(body, "[") ||
		strings.HasPrefix(body, "[^") {
		return "", false
	}
	label, rest, isDefined := strings.Cut(body, "]:")
	if !isDefined || strings.Contains(label, "]") {
		return "", false
	}
	return destination(strings.TrimSpace(rest) + ")")
}

func destination(rest string) (string, bool) {
	rest = strings.TrimLeft(rest, " \t")
	if quoted, isQuoted := strings.CutPrefix(rest, "<"); isQuoted {
		target, _, isClosed := strings.Cut(quoted, ">")
		return target, isClosed
	}
	depth := 0
	for at, char := range rest {
		switch char {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return rest[:at], true
			}
			depth--
		case ' ', '\t', '\r', '\n':
			// A title may follow, and only the parenthesis after it closes the link.
			return rest[:at], strings.Contains(rest[at:], ")")
		}
	}
	return "", false
}

type destinationParts struct {
	path   string
	anchor string
}

func local(target string) (destinationParts, bool) {
	// A placeholder or a site-absolute path names nothing this repository can resolve.
	if target == "" || strings.HasPrefix(target, "/") || strings.ContainsAny(target, "{}$<>") {
		return destinationParts{}, false
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" {
		return destinationParts{}, false
	}
	return destinationParts{path: parsed.Path, anchor: parsed.Fragment}, true
}
