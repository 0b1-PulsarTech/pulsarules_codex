package remindonce

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

func Pick(
	found []review.Reminder, spans []Span, claim func(key string) bool,
) []review.Reminder {
	var picked []review.Reminder
	claims := map[string]bool{}
	for _, hit := range found {
		if !touch(spans, hit) {
			continue
		}
		key := hit.Analyzer + "\x00" + hit.FilePath + "\x00" + hit.Scope
		isFirst, isSeen := claims[key]
		if !isSeen {
			isFirst = claim(key)
			claims[key] = isFirst
		}
		if isFirst {
			picked = append(picked, hit)
		}
	}
	return picked
}

func Notice(hits []review.Reminder) string {
	const maxListed = 3
	if len(hits) == 0 {
		return ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Said once, about the lines you just changed in %s:\n",
		printable.Path(hits[0].FilePath))
	for _, hit := range hits[:min(len(hits), maxListed)] {
		fmt.Fprintf(&out, "  line %d, %s: %s\n    clean way: %s\n",
			hit.LineNumber, hit.Analyzer, printable.Line(hit.Text), printable.Line(hit.Hint))
	}
	if rest := len(hits) - maxListed; rest > 0 {
		fmt.Fprintf(&out, "  ... and %d more\n", rest)
	}
	out.WriteString("If it is on purpose, leave it as it is: nothing fails and it is not repeated.")
	return out.String()
}

type Span struct{ Start, End int }

func touch(spans []Span, hit review.Reminder) bool {
	if hit.SignatureEnd > 0 {
		return overlaps(spans, hit.SignatureStart, hit.SignatureEnd)
	}
	return touches(spans, hit.LineNumber)
}

func touches(spans []Span, line int) bool {
	for _, span := range spans {
		if span.Start <= line && line <= span.End {
			return true
		}
	}
	return false
}

func overlaps(spans []Span, start, end int) bool {
	for _, span := range spans {
		if span.Start <= end && start <= span.End {
			return true
		}
	}
	return false
}

func Spans(req steer.EditRequest, after string) []Span {
	after = strings.ReplaceAll(after, "\r\n", "\n")
	if req.IsWrite || req.WholeFile {
		return []Span{{Start: 1, End: strings.Count(after, "\n") + 1}}
	}
	var spans []Span
	for _, repl := range req.Replacements {
		old := strings.ReplaceAll(repl.Old, "\r\n", "\n")
		replacement := strings.ReplaceAll(repl.New, "\r\n", "\n")
		before, text := sameEnds(old, replacement)
		if text == "" {
			continue
		}
		for from := 0; ; {
			idx := strings.Index(after[from:], replacement)
			if idx < 0 {
				break
			}
			start := strings.Count(after[:from+idx], "\n") + 1 + before
			spans = append(spans, Span{Start: start, End: start + strings.Count(text, "\n")})
			from += idx + len(replacement)
		}
	}
	return spans
}

func sameEnds(old, text string) (before int, changed string) {
	was, now := strings.Split(old, "\n"), strings.Split(text, "\n")
	for len(was) > 0 && len(now) > 0 && was[0] == now[0] {
		was, now = was[1:], now[1:]
		before++
	}
	for len(was) > 0 && len(now) > 0 && was[len(was)-1] == now[len(now)-1] {
		was, now = was[:len(was)-1], now[:len(now)-1]
	}
	return before, strings.Join(now, "\n")
}
